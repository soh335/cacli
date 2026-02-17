package cacli

import (
	"context"
	"fmt"

	geminidataanalytics "cloud.google.com/go/geminidataanalytics/apiv1beta"
	geminidataanalyticspb "cloud.google.com/go/geminidataanalytics/apiv1beta/geminidataanalyticspb"
	"github.com/urfave/cli/v2"
	"google.golang.org/protobuf/encoding/protojson"
)

func runDumpContext(c *cli.Context) error {
	if c.String("agent-id") == "" {
		return fmt.Errorf("--agent-id is required")
	}

	ctx := context.Background()

	client, err := geminidataanalytics.NewDataAgentClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()

	name := dataAgentName(c.String("project"), c.String("location"), c.String("agent-id"))
	agent, err := client.GetDataAgent(ctx, &geminidataanalyticspb.GetDataAgentRequest{
		Name: name,
	})
	if err != nil {
		return fmt.Errorf("failed to get data agent: %w", err)
	}

	daa := agent.GetDataAnalyticsAgent()
	if daa == nil {
		return fmt.Errorf("agent is not a DataAnalyticsAgent")
	}

	agentCtx := daa.GetStagingContext()
	if c.Bool("published") {
		agentCtx = daa.GetPublishedContext()
	}
	if agentCtx == nil {
		return fmt.Errorf("no context found")
	}

	marshaler := protojson.MarshalOptions{
		Multiline: true,
		Indent:    "  ",
	}
	b, err := marshaler.Marshal(agentCtx)
	if err != nil {
		return fmt.Errorf("failed to marshal context: %w", err)
	}

	fmt.Println(string(b))
	return nil
}
