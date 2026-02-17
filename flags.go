package cacli

import "github.com/urfave/cli/v2"

func projectFlagDefs() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:     "project",
			Usage:    "GCP project ID",
			Required: true,
		},
		&cli.StringFlag{
			Name:  "location",
			Usage: "GCP location",
			Value: "global",
		},
	}
}

func agentFlagDefs() []cli.Flag {
	return append(projectFlagDefs(),
		&cli.StringFlag{
			Name:  "agent-id",
			Usage: "Data Agent ID",
		},
		&cli.BoolFlag{
			Name:  "published",
			Usage: "use published context version (default: staging)",
		},
	)
}

func chatFlagDefs() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:  "project",
			Usage: "GCP project ID",
		},
		&cli.StringFlag{
			Name:  "location",
			Usage: "GCP location",
			Value: "global",
		},
		&cli.StringFlag{
			Name:  "agent-id",
			Usage: "Data Agent ID",
		},
		&cli.BoolFlag{
			Name:  "published",
			Usage: "use published context version (default: staging)",
		},
		&cli.StringFlag{
			Name:  "inline-context",
			Usage: "inline context JSON file path",
		},
		&cli.StringFlag{
			Name:  "conversation",
			Usage: "conversation ID to resume",
		},
	}
}
