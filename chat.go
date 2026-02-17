package cacli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	geminidataanalytics "cloud.google.com/go/geminidataanalytics/apiv1beta"
	geminidataanalyticspb "cloud.google.com/go/geminidataanalytics/apiv1beta/geminidataanalyticspb"
	"github.com/nyaosorg/go-readline-ny"
	"github.com/nyaosorg/go-readline-ny/simplehistory"
	"github.com/urfave/cli/v2"
	"google.golang.org/protobuf/encoding/protojson"
)

type chatConfig struct {
	project          string
	location         string
	agentID          string
	contextVersion   geminidataanalyticspb.DataAgentContext_ContextVersion
	inlineCtx        *geminidataanalyticspb.Context
	conversationName string
}

func runChat(c *cli.Context) error {
	project := c.String("project")
	location := c.String("location")
	agentID := c.String("agent-id")
	published := c.Bool("published")
	inlineContext := c.String("inline-context")
	conversation := c.String("conversation")
	args := c.Args().Slice()

	if err := validateChatArgs(project, agentID, inlineContext, conversation); err != nil {
		return err
	}

	contextVersion := geminidataanalyticspb.DataAgentContext_STAGING
	if published {
		contextVersion = geminidataanalyticspb.DataAgentContext_PUBLISHED
	}

	inlineCtx, err := loadInlineContext(inlineContext)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client, err := geminidataanalytics.NewDataChatClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()

	cfg := chatConfig{
		project:        project,
		location:       location,
		agentID:        agentID,
		contextVersion: contextVersion,
		inlineCtx:      inlineCtx,
	}

	cfg, conversationCreated, err := ensureConversation(ctx, client, cfg, conversation, len(args) > 0)
	if err != nil {
		return err
	}

	if len(args) > 0 {
		runOneShot(ctx, client, cfg, args)
		return nil
	}

	runREPL(ctx, client, cfg)

	if conversationCreated {
		parts := strings.Split(cfg.conversationName, "/")
		convID := parts[len(parts)-1]
		fmt.Fprintf(os.Stderr, "\nTo resume this conversation:\n  %s --project=%s --agent-id=%s --conversation=%s\n", os.Args[0], project, agentID, convID)
	}

	return nil
}

func validateChatArgs(project, agentID, inlineContext, conversation string) error {
	if project == "" {
		return fmt.Errorf("--project is required")
	}
	if inlineContext == "" && agentID == "" {
		return fmt.Errorf("either --agent-id or --inline-context is required")
	}
	if conversation != "" && inlineContext != "" {
		return fmt.Errorf("--conversation and --inline-context cannot be used together")
	}
	if conversation != "" && agentID == "" {
		return fmt.Errorf("--agent-id is required when --conversation is specified")
	}
	return nil
}

func loadInlineContext(path string) (*geminidataanalyticspb.Context, error) {
	if path == "" {
		return nil, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read inline context file: %w", err)
	}

	inlineCtx := &geminidataanalyticspb.Context{}
	if err := protojson.Unmarshal(data, inlineCtx); err != nil {
		return nil, fmt.Errorf("failed to unmarshal inline context: %w", err)
	}

	return inlineCtx, nil
}

func ensureConversation(ctx context.Context, client *geminidataanalytics.DataChatClient, cfg chatConfig, conversation string, hasOneShotArgs bool) (chatConfig, bool, error) {
	if conversation != "" {
		convName := conversationName(cfg.project, cfg.location, conversation)
		if _, err := client.GetConversation(ctx, &geminidataanalyticspb.GetConversationRequest{Name: convName}); err != nil {
			return chatConfig{}, false, fmt.Errorf("failed to get conversation: %w", err)
		}
		cfg.conversationName = convName
		fmt.Fprintf(os.Stderr, "Resuming conversation: %s\n", convName)
		return cfg, false, nil
	}

	if cfg.inlineCtx != nil || hasOneShotArgs {
		return cfg, false, nil
	}

	conv, err := client.CreateConversation(ctx, &geminidataanalyticspb.CreateConversationRequest{
		Parent: parentName(cfg.project, cfg.location),
		Conversation: &geminidataanalyticspb.Conversation{
			Agents: []string{
				dataAgentName(cfg.project, cfg.location, cfg.agentID),
			},
		},
	})
	if err != nil {
		return chatConfig{}, false, fmt.Errorf("failed to create conversation: %w", err)
	}
	cfg.conversationName = conv.GetName()
	fmt.Fprintf(os.Stderr, "Created conversation: %s\n", conv.GetName())
	return cfg, true, nil
}

func runREPL(ctx context.Context, client *geminidataanalytics.DataChatClient, cfg chatConfig) {
	var messages []*geminidataanalyticspb.Message

	history := simplehistory.New()
	editor := &readline.Editor{
		PromptWriter: func(w io.Writer) (int, error) {
			return io.WriteString(w, "> ")
		},
		History: history,
	}

	for {
		line, err := editor.ReadLine(ctx)
		if err != nil {
			break
		}
		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}
		if input == "quit" || input == "exit" {
			break
		}
		history.Add(line)
		messages = sendQuery(ctx, client, messages, cfg, input)
	}
}

func runOneShot(ctx context.Context, client *geminidataanalytics.DataChatClient, cfg chatConfig, args []string) {
	query := strings.Join(args, " ")
	sendQuery(ctx, client, nil, cfg, query)
}

func sendQuery(ctx context.Context, client *geminidataanalytics.DataChatClient, messages []*geminidataanalyticspb.Message, cfg chatConfig, query string) []*geminidataanalyticspb.Message {
	req, messages := buildChatRequest(messages, cfg, query)

	stream, err := client.Chat(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chat error: %v\n", err)
		return messages
	}

	return receiveStream(stream, messages, cfg.conversationName == "")
}

func buildChatRequest(messages []*geminidataanalyticspb.Message, cfg chatConfig, query string) (*geminidataanalyticspb.ChatRequest, []*geminidataanalyticspb.Message) {
	userMsg := &geminidataanalyticspb.Message{
		Kind: &geminidataanalyticspb.Message_UserMessage{
			UserMessage: &geminidataanalyticspb.UserMessage{
				Kind: &geminidataanalyticspb.UserMessage_Text{
					Text: query,
				},
			},
		},
	}

	req := &geminidataanalyticspb.ChatRequest{
		Parent: parentName(cfg.project, cfg.location),
	}

	if cfg.conversationName != "" {
		req.Messages = []*geminidataanalyticspb.Message{userMsg}
		req.ContextProvider = &geminidataanalyticspb.ChatRequest_ConversationReference{
			ConversationReference: &geminidataanalyticspb.ConversationReference{
				Conversation: cfg.conversationName,
				DataAgentContext: &geminidataanalyticspb.DataAgentContext{
					DataAgent:      dataAgentName(cfg.project, cfg.location, cfg.agentID),
					ContextVersion: cfg.contextVersion,
				},
			},
		}
	} else {
		messages = append(messages, userMsg)
		req.Messages = messages
		if cfg.inlineCtx != nil {
			req.ContextProvider = &geminidataanalyticspb.ChatRequest_InlineContext{
				InlineContext: cfg.inlineCtx,
			}
		} else {
			req.ContextProvider = &geminidataanalyticspb.ChatRequest_DataAgentContext{
				DataAgentContext: &geminidataanalyticspb.DataAgentContext{
					DataAgent:      dataAgentName(cfg.project, cfg.location, cfg.agentID),
					ContextVersion: cfg.contextVersion,
				},
			}
		}
	}

	return req, messages
}

func receiveStream(stream geminidataanalyticspb.DataChatService_ChatClient, messages []*geminidataanalyticspb.Message, appendMessages bool) []*geminidataanalyticspb.Message {
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "recv error: %v\n", err)
			break
		}
		if appendMessages {
			messages = append(messages, msg)
		}
		printMessage(msg)
	}

	return messages
}
