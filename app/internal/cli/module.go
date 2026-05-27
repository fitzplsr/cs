package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newModuleCommand(cfg *app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "module", Short: "Work with course modules"}
	cmd.AddCommand(newModuleListCommand(cfg))
	return cmd
}

func newModuleListCommand(cfg *app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List modules and statuses",
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			for _, module := range manifest.Modules {
				status := progress.ModuleLocked
				if moduleState, ok := state.Modules[module.ID]; ok {
					status = moduleState.Status
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s\tweek=%d\t%s\t%s\n", module.ID, module.Week, status, module.Title)
			}
			return nil
		},
	}
}
