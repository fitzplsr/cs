package cli

import (
	"fmt"
	"os/exec"
	"strings"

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
	cmd.AddCommand(newCheckChangedCommand(cfg, &yes, &ci))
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

func newCheckChangedCommand(cfg *app.Config, yes *bool, ci *bool) *cobra.Command {
	var base string
	var paths []string
	cmd := &cobra.Command{
		Use:   "changed",
		Short: "Run checks for tasks touched by changed files",
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			changed := paths
			if len(changed) == 0 {
				changed, err = gitChangedPaths(cfg.Root, base)
				if err != nil {
					return err
				}
			}
			tasks := checks.TasksForChangedPaths(manifest, changed)
			if len(tasks) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No changed task checks")
				return nil
			}
			for _, task := range tasks {
				result, err := checks.RunTask(cfg.Root, manifest, state, task.ID, checks.Options{Now: cfg.Now, AssumeYes: *yes, CI: *ci, Output: cmd.OutOrStdout()})
				if err != nil {
					return err
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", result.TaskID, result.Status)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&base, "base", "", "base git ref for changed-file detection")
	cmd.Flags().StringSliceVar(&paths, "paths", nil, "explicit changed paths, comma-separated or repeated")
	return cmd
}

func gitChangedPaths(root string, base string) ([]string, error) {
	args := []string{"diff", "--name-only"}
	if base != "" {
		args = append(args, base+"...HEAD")
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff changed paths: %w", err)
	}
	var paths []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			paths = append(paths, line)
		}
	}
	return paths, nil
}
