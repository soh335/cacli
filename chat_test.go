package cacli

import (
	"testing"

	geminidataanalyticspb "cloud.google.com/go/geminidataanalytics/apiv1beta/geminidataanalyticspb"
)

func TestValidateChatArgs(t *testing.T) {
	tests := []struct {
		name          string
		project       string
		agentID       string
		inlineContext string
		conversation  string
		wantErr       bool
	}{
		{
			name:          "missing project",
			project:       "",
			agentID:       "agent",
			inlineContext: "",
			conversation:  "",
			wantErr:       true,
		},
		{
			name:          "missing agent and inline context",
			project:       "p",
			agentID:       "",
			inlineContext: "",
			conversation:  "",
			wantErr:       true,
		},
		{
			name:          "conversation and inline context",
			project:       "p",
			agentID:       "agent",
			inlineContext: "context.json",
			conversation:  "conv",
			wantErr:       true,
		},
		{
			name:          "conversation without agent",
			project:       "p",
			agentID:       "",
			inlineContext: "",
			conversation:  "conv",
			wantErr:       true,
		},
		{
			name:          "agent context",
			project:       "p",
			agentID:       "agent",
			inlineContext: "",
			conversation:  "",
			wantErr:       false,
		},
		{
			name:          "inline context",
			project:       "p",
			agentID:       "",
			inlineContext: "context.json",
			conversation:  "",
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateChatArgs(tt.project, tt.agentID, tt.inlineContext, tt.conversation)
			if tt.wantErr && err == nil {
				t.Fatal("expected error but got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestBuildChatRequestForConversation(t *testing.T) {
	existingMessages := []*geminidataanalyticspb.Message{
		{
			Kind: &geminidataanalyticspb.Message_UserMessage{
				UserMessage: &geminidataanalyticspb.UserMessage{
					Kind: &geminidataanalyticspb.UserMessage_Text{Text: "old"},
				},
			},
		},
	}

	cfg := chatConfig{
		project:          "proj",
		location:         "global",
		agentID:          "agent",
		contextVersion:   geminidataanalyticspb.DataAgentContext_STAGING,
		conversationName: "projects/proj/locations/global/conversations/conv1",
	}

	req, returnedMessages := buildChatRequest(existingMessages, cfg, "hello")

	if req.GetParent() != "projects/proj/locations/global" {
		t.Fatalf("unexpected parent: %s", req.GetParent())
	}
	if len(req.GetMessages()) != 1 {
		t.Fatalf("unexpected messages len: %d", len(req.GetMessages()))
	}
	if req.GetMessages()[0].GetUserMessage().GetText() != "hello" {
		t.Fatalf("unexpected user message text: %s", req.GetMessages()[0].GetUserMessage().GetText())
	}
	if len(returnedMessages) != len(existingMessages) {
		t.Fatalf("messages should not be appended in conversation mode: got %d want %d", len(returnedMessages), len(existingMessages))
	}

	ref := req.GetConversationReference()
	if ref == nil {
		t.Fatal("conversation reference should be set")
	}
	if ref.GetConversation() != cfg.conversationName {
		t.Fatalf("unexpected conversation name: %s", ref.GetConversation())
	}
	wantDataAgent := "projects/proj/locations/global/dataAgents/agent"
	if ref.GetDataAgentContext().GetDataAgent() != wantDataAgent {
		t.Fatalf("unexpected data agent name: %s", ref.GetDataAgentContext().GetDataAgent())
	}
}

func TestBuildChatRequestForInlineContext(t *testing.T) {
	existingMessages := []*geminidataanalyticspb.Message{
		{
			Kind: &geminidataanalyticspb.Message_UserMessage{
				UserMessage: &geminidataanalyticspb.UserMessage{
					Kind: &geminidataanalyticspb.UserMessage_Text{Text: "old"},
				},
			},
		},
	}
	inlineCtx := &geminidataanalyticspb.Context{}

	cfg := chatConfig{
		project:        "proj",
		location:       "global",
		contextVersion: geminidataanalyticspb.DataAgentContext_STAGING,
		inlineCtx:      inlineCtx,
	}

	req, returnedMessages := buildChatRequest(existingMessages, cfg, "hello")

	if len(returnedMessages) != 2 {
		t.Fatalf("messages should be appended in inline context mode: got %d", len(returnedMessages))
	}
	if req.GetInlineContext() == nil {
		t.Fatal("inline context should be set")
	}
	if req.GetInlineContext() != inlineCtx {
		t.Fatal("inline context pointer should be preserved")
	}
}

func TestBuildChatRequestForDataAgentContext(t *testing.T) {
	cfg := chatConfig{
		project:        "proj",
		location:       "global",
		agentID:        "agent",
		contextVersion: geminidataanalyticspb.DataAgentContext_PUBLISHED,
	}

	req, returnedMessages := buildChatRequest(nil, cfg, "hello")

	if len(returnedMessages) != 1 {
		t.Fatalf("messages should contain one user message: got %d", len(returnedMessages))
	}
	dataAgentCtx := req.GetDataAgentContext()
	if dataAgentCtx == nil {
		t.Fatal("data agent context should be set")
	}
	if dataAgentCtx.GetDataAgent() != "projects/proj/locations/global/dataAgents/agent" {
		t.Fatalf("unexpected data agent name: %s", dataAgentCtx.GetDataAgent())
	}
	if dataAgentCtx.GetContextVersion() != geminidataanalyticspb.DataAgentContext_PUBLISHED {
		t.Fatalf("unexpected context version: %v", dataAgentCtx.GetContextVersion())
	}
}
