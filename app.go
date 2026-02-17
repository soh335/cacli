package cacli

import (
	"github.com/urfave/cli/v2"
)

func NewApp() *cli.App {
	return &cli.App{
		Name:   "cacli",
		Usage:  "Conversational Analytics CLI",
		Flags:  chatFlagDefs(),
		Action: runChat,
		Commands: []*cli.Command{
			{
				Name:  "conversation",
				Usage: "manage conversations",
				Subcommands: []*cli.Command{
					{
						Name:   "list",
						Usage:  "list conversations",
						Flags:  projectFlagDefs(),
						Action: runConversationList,
					},
				},
			},
			{
				Name:   "dump-context",
				Usage:  "dump Data Agent context",
				Flags:  agentFlagDefs(),
				Action: runDumpContext,
			},
			{
				Name:  "agent",
				Usage: "manage Data Agents",
				Subcommands: []*cli.Command{
					{
						Name:  "create",
						Usage: "create a new Data Agent",
						Flags: append(projectFlagDefs(),
							&cli.StringFlag{
								Name: "agent-id",
							},
							&cli.StringFlag{
								Name:     "display-name",
								Required: true,
							},
							&cli.StringFlag{
								Name: "description",
							},
							&cli.StringFlag{
								Name:     "context",
								Required: true,
							},
						),
						Action: runAgentCreate,
					},
					{
						Name:  "update",
						Usage: "update a Data Agent",
						Flags: append(projectFlagDefs(),
							&cli.StringFlag{
								Name:     "agent-id",
								Required: true,
							},
							&cli.StringFlag{
								Name: "display-name",
							},
							&cli.StringFlag{
								Name: "description",
							},
							&cli.StringFlag{
								Name: "context",
							},
						),
						Action: runAgentUpdate,
					},
					{
						Name:  "publish",
						Usage: "publish staging context to production",
						Flags: append(projectFlagDefs(),
							&cli.StringFlag{
								Name:     "agent-id",
								Required: true,
							},
						),
						Action: runAgentPublish,
					},
				},
			},
		},
	}
}
