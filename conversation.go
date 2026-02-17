package cacli

import (
	"context"
	"fmt"
	"strings"

	geminidataanalytics "cloud.google.com/go/geminidataanalytics/apiv1beta"
	geminidataanalyticspb "cloud.google.com/go/geminidataanalytics/apiv1beta/geminidataanalyticspb"
	"github.com/urfave/cli/v2"
	"google.golang.org/api/iterator"
)

func runConversationList(c *cli.Context) error {
	project := c.String("project")
	location := c.String("location")

	ctx := context.Background()

	client, err := geminidataanalytics.NewDataChatClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()

	it := client.ListConversations(ctx, &geminidataanalyticspb.ListConversationsRequest{
		Parent: parentName(project, location),
	})
	for {
		conv, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return fmt.Errorf("list conversations error: %w", err)
		}
		parts := strings.Split(conv.GetName(), "/")
		convID := parts[len(parts)-1]
		created := ""
		if t := conv.GetCreateTime(); t != nil {
			created = t.AsTime().Local().Format("2006-01-02 15:04:05")
		}
		lastUsed := ""
		if t := conv.GetLastUsedTime(); t != nil {
			lastUsed = t.AsTime().Local().Format("2006-01-02 15:04:05")
		}
		fmt.Printf("%s\tcreated=%s\tlast_used=%s\n", convID, created, lastUsed)
	}
	return nil
}
