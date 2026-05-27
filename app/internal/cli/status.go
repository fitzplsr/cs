package cli

import (
	"fmt"
	"os/exec"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newStatusCommand(cfg *app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show course progress status",
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Current module: %s\n", state.CurrentModule)
			for _, module := range manifest.Modules {
				moduleState := state.Modules[module.ID]
				fmt.Fprintf(cmd.OutOrStdout(), "\n%s %s [%s]\n", module.ID, module.Title, moduleState.Status)
				for _, task := range module.Tasks {
					taskState := moduleState.Tasks[task.ID]
					fmt.Fprintf(cmd.OutOrStdout(), "- %s %s [%s] attempts=%d last_check=%s\n", task.ID, task.Title, taskState.Status, taskState.Attempts, taskState.LastCheckRun)
				}
			}
			if out, err := gitCombined(cfg.Root, "status", "--short"); err == nil && string(out) != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "\nUncommitted files:\n%s", out)
			}
			if _, err := exec.LookPath("gh"); err == nil {
				if out, err := ghCombined(cfg.Root, "pr", "list", "--state", "open", "--limit", "5"); err == nil && string(out) != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "\nOpen pull requests:\n%s", out)
				}
			}
			return nil
		},
	}
}
