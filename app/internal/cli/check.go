package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/checks"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newCheckCommand(cfg *app.Config) *cobra.Command {
	var yes bool
	var ci bool
	cmd := &cobra.Command{
		Use:   "check TASK_ID",
		Short: "Run task checks",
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
			result, err := checks.RunTask(cfg.Root, manifest, state, args[0], checks.Options{Now: cfg.Now, AssumeYes: yes, CI: ci, Output: cmd.OutOrStdout()})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", result.TaskID, result.Status)
			return nil
		},
	}
	cmd.PersistentFlags().BoolVar(&yes, "yes", false, "run manifest commands without interactive confirmation")
	cmd.PersistentFlags().BoolVar(&ci, "ci", false, "run in CI mode")
	cmd.AddCommand(newCheckModuleCommand(cfg, &yes, &ci))
	return cmd
}

func newCheckModuleCommand(cfg *app.Config, yes *bool, ci *bool) *cobra.Command {
	return &cobra.Command{
		Use:   "module MODULE_ID",
		Short: "Run all checks in a module",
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
			results, err := checks.RunModule(cfg.Root, manifest, state, args[0], checks.Options{Now: cfg.Now, AssumeYes: *yes, CI: *ci, Output: cmd.OutOrStdout()})
			if err != nil {
				return err
			}
			for _, result := range results {
				fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", result.TaskID, result.Status)
			}
			return nil
		},
	}
}
