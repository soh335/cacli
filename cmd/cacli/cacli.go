package main

import (
	"fmt"
	"os"

	"github.com/soh335/cacli"
)

func main() {
	app := cacli.NewApp()
	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
