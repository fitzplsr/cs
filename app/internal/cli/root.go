package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"github.com/spf13/cobra"
)

func NewRoot(cfg app.Config) *cobra.Command {
	runtime := cfg
	if runtime.Version == "" {
		runtime.Version = "dev"
	}
	defaults := app.DefaultConfig()
	if runtime.Stdout == nil {
		runtime.Stdout = defaults.Stdout
	}
	if runtime.Stderr == nil {
		runtime.Stderr = defaults.Stderr
	}
	if runtime.Stdin == nil {
		runtime.Stdin = defaults.Stdin
	}
	if runtime.Now == nil {
		runtime.Now = defaults.Now
	}

	cmd := &cobra.Command{
		Use:           "csctl",
		Short:         "Local CS course progress tracker",
		Version:       runtime.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.SetOut(runtime.Stdout)
	cmd.SetErr(runtime.Stderr)
	cmd.SetIn(runtime.Stdin)
	cmd.PersistentFlags().StringVar(&runtime.Root, "root", runtime.Root, "course repository root")
	cmd.SetVersionTemplate(fmt.Sprintf("csctl %s\n", runtime.Version))
	cmd.AddCommand(newInitCommand(&runtime))
	cmd.AddCommand(newStatusCommand(&runtime))
	cmd.AddCommand(newModuleCommand(&runtime))
	cmd.AddCommand(newTaskCommand(&runtime))
	cmd.AddCommand(newCheckCommand(&runtime))
	cmd.AddCommand(newNoteCommand(&runtime))
	cmd.AddCommand(newReportCommand(&runtime))
	cmd.AddCommand(newGitCommand(&runtime))
	cmd.AddCommand(newMentorCommand(&runtime))
	cmd.AddCommand(newServeCommand(&runtime))
	return cmd
}
