package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/learner"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newTaskCommand(cfg *app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "task", Short: "Work with course tasks"}
	cmd.AddCommand(newTaskListCommand(cfg))
	cmd.AddCommand(newTaskShowCommand(cfg))
	cmd.AddCommand(newTaskStartCommand(cfg))
	return cmd
}

func newTaskListCommand(cfg *app.Config) *cobra.Command {
	var moduleFilter string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tasks and statuses",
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
				if moduleFilter != "" && module.ID != moduleFilter {
					continue
				}
				moduleState := state.Modules[module.ID]
				for _, task := range module.Tasks {
					taskState := moduleState.Tasks[task.ID]
					fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\n", task.ID, module.ID, taskState.Status, task.Title)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&moduleFilter, "module", "", "filter by module id")
	return cmd
}

func newTaskShowCommand(cfg *app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "show TASK_ID",
		Short: "Show task details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			task, ok := manifest.TaskByID(args[0])
			if !ok {
				return fmt.Errorf("task %s not found", args[0])
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n\n", task.ID, task.Title)
			fmt.Fprintf(cmd.OutOrStdout(), "Module: %s\nWorkspace: %s\nDifficulty: %s\n\n", task.ModuleID, task.Workspace, task.Difficulty)
			fmt.Fprintf(cmd.OutOrStdout(), "Instructions:\n%s\n\n", task.Instructions)
			if len(task.Evidence) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "Evidence:")
				for _, evidence := range task.Evidence {
					fmt.Fprintf(cmd.OutOrStdout(), "- %s\n", evidence.Path)
				}
				fmt.Fprintln(cmd.OutOrStdout())
			}
			if len(task.Checks) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "Checks:")
				for _, check := range task.Checks {
					fmt.Fprintf(cmd.OutOrStdout(), "- %s (%s): %s\n", check.ID, check.Kind, check.Command)
				}
			}
			return nil
		},
	}
}

func newTaskStartCommand(cfg *app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "start TASK_ID",
		Short: "Start a course task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskID := args[0]
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			result, err := learner.StartTask(cfg.Root, manifest, state, taskID)
			if err != nil {
				return err
			}
			task := result.Task
			fmt.Fprintf(cmd.OutOrStdout(), "Started task %s\nWorkspace: %s\nInstructions: %s\n", task.ID, task.Workspace, task.Instructions)
			return nil
		},
	}
}
