package cli

import (
	"fmt"
	"strings"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/gitops"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newGitCommand(cfg *app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "git", Short: "Git and GitHub automation"}
	cmd.AddCommand(newGitBranchTaskCommand(cfg))
	cmd.AddCommand(newGitCommitProgressCommand(cfg))
	cmd.AddCommand(newGitSubmitCommand(cfg))
	return cmd
}

func newGitBranchTaskCommand(cfg *app.Config) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "branch-task TASK_OR_MODULE_ID",
		Short: "Create a task branch",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			prefix := manifest.Settings.ProgressBranchPrefix
			if prefix == "" {
				prefix = "task/"
			}
			title := args[0]
			if task, ok := manifest.TaskByID(args[0]); ok {
				title = task.Title
			}
			branch := gitops.BranchName(prefix, args[0], title)
			if dryRun {
				fmt.Fprintln(cmd.OutOrStdout(), branch)
				return nil
			}
			client := gitops.Client{Root: cfg.Root}
			if out, err := client.RunGit("checkout", "-b", branch); err != nil {
				return fmt.Errorf("git checkout -b failed: %w\n%s", err, out)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created branch %s\n", branch)
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print branch name without creating it")
	return cmd
}

func newGitCommitProgressCommand(cfg *app.Config) *cobra.Command {
	var message string
	var yes bool
	cmd := &cobra.Command{
		Use:   "commit-progress",
		Short: "Commit course progress files",
		RunE: func(cmd *cobra.Command, args []string) error {
			if message == "" {
				return fmt.Errorf("--message is required")
			}
			client := gitops.Client{Root: cfg.Root}
			if out, err := client.RunGit("status", "--short"); err != nil {
				return fmt.Errorf("git status failed: %w\n%s", err, out)
			} else if !yes {
				fmt.Fprintf(cmd.OutOrStdout(), "Files to commit:\n%s", out)
				return fmt.Errorf("rerun with --yes to commit")
			}
			if out, err := client.RunGit("add", "course", "workspace", "vault", "progress"); err != nil {
				return fmt.Errorf("git add failed: %w\n%s", err, out)
			}
			if out, err := client.RunGit("commit", "-m", message); err != nil {
				return fmt.Errorf("git commit failed: %w\n%s", err, out)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Committed progress: %s\n", message)
			return nil
		},
	}
	cmd.Flags().StringVar(&message, "message", "", "commit message")
	cmd.Flags().BoolVar(&yes, "yes", false, "commit without confirmation")
	return cmd
}

func newGitSubmitCommand(cfg *app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "submit TASK_ID",
		Short: "Commit, push, and create a pull request",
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
			task, ok := manifest.TaskByID(args[0])
			if !ok {
				return fmt.Errorf("task %s not found", args[0])
			}
			taskState := state.Modules[task.ModuleID].Tasks[task.ID]
			if taskState.Status != progress.TaskCheckPassed {
				return fmt.Errorf("task %s checks are not passed", task.ID)
			}
			client := gitops.Client{Root: cfg.Root}
			if out, err := client.RunGit("add", "course", "workspace", "vault", "progress"); err != nil {
				return fmt.Errorf("git add failed: %w\n%s", err, out)
			}
			if out, err := client.RunGit("commit", "-m", task.ID+" submission"); err != nil {
				return fmt.Errorf("git commit failed: %w\n%s", err, out)
			}
			branchBytes, err := client.RunGit("branch", "--show-current")
			if err != nil {
				return fmt.Errorf("git branch failed: %w\n%s", err, branchBytes)
			}
			branch := strings.TrimSpace(string(branchBytes))
			base := manifest.Settings.DefaultBranch
			if base == "" {
				base = "main"
			}
			if out, err := client.RunGit("push", "-u", "origin", branch); err != nil {
				fmt.Fprintf(cmd.OutOrStdout(), "Manual PR commands:\n%s", gitops.ManualPRCommands(branch, base, task.ID))
				return fmt.Errorf("git push failed: %w\n%s", err, out)
			}
			if client.HasGH() {
				out, err := client.RunGH("pr", "create", "--base", base, "--head", branch, "--title", task.ID, "--body", "Course task submission")
				if err != nil {
					return fmt.Errorf("gh pr create failed: %w\n%s", err, out)
				}
				fmt.Fprint(cmd.OutOrStdout(), string(out))
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "gh not found. Manual PR commands:\n%s", gitops.ManualPRCommands(branch, base, task.ID))
			return nil
		},
	}
}
