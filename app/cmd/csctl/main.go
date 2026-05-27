package main

import (
	"context"
	"fmt"
	"os"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/cli"
)

func main() {
	cmd := cli.NewRoot(app.DefaultConfig())
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
