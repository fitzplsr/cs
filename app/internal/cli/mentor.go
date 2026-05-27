package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/mentor"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newMentorCommand(cfg *app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "mentor", Short: "Apply mentor reviews"}
	cmd.AddCommand(newMentorApplyReviewCommand(cfg))
	return cmd
}

func newMentorApplyReviewCommand(cfg *app.Config) *cobra.Command {
	var status string
	var score int
	cmd := &cobra.Command{
		Use:   "apply-review MODULE_ID",
		Short: "Apply mentor review result",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			review := mentor.Review{ModuleID: args[0], Status: status, Score: score}
			if err := mentor.ApplyReview(cfg.Root, state, review); err != nil {
				return err
			}
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			progress.UnlockAvailableModules(state, manifest)
			if err := progress.Save(cfg.Root, state); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Applied mentor review %s %s %d\n", args[0], status, score)
			return nil
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "mentor status")
	cmd.Flags().IntVar(&score, "score", 0, "mentor score")
	_ = cmd.MarkFlagRequired("status")
	return cmd
}
