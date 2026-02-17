package cacli

import (
	"context"
	"fmt"
	"io"
	"os"

	geminidataanalytics "cloud.google.com/go/geminidataanalytics/apiv1beta"
	geminidataanalyticspb "cloud.google.com/go/geminidataanalytics/apiv1beta/geminidataanalyticspb"
	"github.com/urfave/cli/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func readContextJSON(path string) (*geminidataanalyticspb.Context, error) {
	if path == "" {
		return nil, fmt.Errorf("--context is required")
	}

	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("empty context data")
	}

	ctx := &geminidataanalyticspb.Context{}
	if err := protojson.Unmarshal(data, ctx); err != nil {
		return nil, err
	}

	return ctx, nil
}

func runAgentCreate(c *cli.Context) error {
	project := c.String("project")
	location := c.String("location")
	agentID := c.String("agent-id")
	displayName := c.String("display-name")
	description := c.String("description")
	contextPath := c.String("context")

	agentCtx, err := readContextJSON(contextPath)
	if err != nil {
		return fmt.Errorf("failed to read context: %w", err)
	}

	ctx := context.Background()

	client, err := geminidataanalytics.NewDataAgentClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()

	req := &geminidataanalyticspb.CreateDataAgentRequest{
		Parent:      parentName(project, location),
		DataAgentId: agentID,
		DataAgent: &geminidataanalyticspb.DataAgent{
			DisplayName: displayName,
			Description: description,
			Type: &geminidataanalyticspb.DataAgent_DataAnalyticsAgent{
				DataAnalyticsAgent: &geminidataanalyticspb.DataAnalyticsAgent{
					StagingContext: agentCtx,
				},
			},
		},
	}

	agent, err := client.CreateDataAgentSync(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to create agent: %w", err)
	}

	fmt.Fprintf(os.Stderr, "created agent: %s\n", agent.GetName())
	fmt.Println(agent.GetName())
	return nil
}

func runAgentUpdate(c *cli.Context) error {
	project := c.String("project")
	location := c.String("location")
	agentID := c.String("agent-id")
	displayName := c.String("display-name")
	description := c.String("description")
	contextPath := c.String("context")

	if contextPath == "" && displayName == "" && description == "" {
		return fmt.Errorf("at least one of --context, --display-name, or --description is required")
	}

	name := dataAgentName(project, location, agentID)
	da := &geminidataanalyticspb.DataAgent{
		Name: name,
	}

	var paths []string

	if contextPath != "" {
		agentCtx, err := readContextJSON(contextPath)
		if err != nil {
			return fmt.Errorf("failed to read context: %w", err)
		}
		da.Type = &geminidataanalyticspb.DataAgent_DataAnalyticsAgent{
			DataAnalyticsAgent: &geminidataanalyticspb.DataAnalyticsAgent{
				StagingContext: agentCtx,
			},
		}
		paths = append(paths, "data_analytics_agent.staging_context")
	}

	if displayName != "" {
		da.DisplayName = displayName
		paths = append(paths, "display_name")
	}

	if description != "" {
		da.Description = description
		paths = append(paths, "description")
	}

	ctx := context.Background()

	client, err := geminidataanalytics.NewDataAgentClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()

	req := &geminidataanalyticspb.UpdateDataAgentRequest{
		DataAgent:  da,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: paths},
	}

	agent, err := client.UpdateDataAgentSync(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to update agent: %w", err)
	}

	fmt.Fprintf(os.Stderr, "updated agent: %s\n", agent.GetName())
	fmt.Println(agent.GetName())
	return nil
}

func runAgentPublish(c *cli.Context) error {
	project := c.String("project")
	location := c.String("location")
	agentID := c.String("agent-id")

	ctx := context.Background()
	client, err := geminidataanalytics.NewDataAgentClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()

	name := dataAgentName(project, location, agentID)
	agent, err := client.GetDataAgent(ctx, &geminidataanalyticspb.GetDataAgentRequest{Name: name})
	if err != nil {
		return fmt.Errorf("failed to get agent: %w", err)
	}

	daa := agent.GetDataAnalyticsAgent()
	if daa == nil {
		return fmt.Errorf("agent is not a DataAnalyticsAgent")
	}
	stagingCtx := daa.GetStagingContext()
	if stagingCtx == nil {
		return fmt.Errorf("no staging context found")
	}

	da := &geminidataanalyticspb.DataAgent{
		Name: name,
		Type: &geminidataanalyticspb.DataAgent_DataAnalyticsAgent{
			DataAnalyticsAgent: &geminidataanalyticspb.DataAnalyticsAgent{
				PublishedContext: stagingCtx,
			},
		},
	}
	req := &geminidataanalyticspb.UpdateDataAgentRequest{
		DataAgent:  da,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"data_analytics_agent.published_context"}},
	}
	updated, err := client.UpdateDataAgentSync(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to publish agent: %w", err)
	}

	fmt.Fprintf(os.Stderr, "published agent: %s\n", updated.GetName())
	fmt.Println(updated.GetName())
	return nil
}
