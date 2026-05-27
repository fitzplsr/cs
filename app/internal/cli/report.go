package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/learner"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newReportCommand(cfg *app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "report", Short: "Generate reports"}
	cmd.AddCommand(newReportWeekCommand(cfg))
	return cmd
}

func newReportWeekCommand(cfg *app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "week MODULE_ID",
		Short: "Generate weekly module report",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			result, err := learner.GenerateWeekReport(cfg.Root, manifest, state, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Generated report %s\n", result.Path)
			return nil
		},
	}
}
