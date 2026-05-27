package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"github.com/spf13/cobra"
)

func NewRoot(cfg app.Config) *cobra.Command {
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	if cfg.Stdout == nil {
		cfg.Stdout = app.DefaultConfig().Stdout
	}
	if cfg.Stderr == nil {
		cfg.Stderr = app.DefaultConfig().Stderr
	}
	if cfg.Stdin == nil {
		cfg.Stdin = app.DefaultConfig().Stdin
	}
	if cfg.Now == nil {
		cfg.Now = app.DefaultConfig().Now
	}

	cmd := &cobra.Command{
		Use:           "csctl",
		Short:         "Local CS course progress tracker",
		Version:       cfg.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.SetOut(cfg.Stdout)
	cmd.SetErr(cfg.Stderr)
	cmd.SetIn(cfg.Stdin)
	cmd.PersistentFlags().StringVar(&cfg.Root, "root", cfg.Root, "course repository root")
	cmd.SetVersionTemplate(fmt.Sprintf("csctl %s\n", cfg.Version))
	return cmd
}
