package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/vault"
	"github.com/spf13/cobra"
)

func newTaskCommand(cfg *app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "task", Short: "Work with course tasks"}
	cmd.AddCommand(newTaskStartCommand(cfg))
	return cmd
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
			task, ok := manifest.TaskByID(taskID)
			if !ok {
				return fmt.Errorf("task %s not found", taskID)
			}
			moduleState := state.Modules[task.ModuleID]
			if moduleState.Status != progress.ModuleActive {
				return fmt.Errorf("module %s is not active", task.ModuleID)
			}
			taskState := moduleState.Tasks[taskID]
			taskState.Status = progress.TaskInProgress
			moduleState.Tasks[taskID] = taskState
			state.Modules[task.ModuleID] = moduleState
			if err := os.MkdirAll(filepath.Join(cfg.Root, task.Workspace), 0o755); err != nil {
				return err
			}
			if err := vault.CreateTaskNote(cfg.Root, task); err != nil {
				return err
			}
			if err := progress.Save(cfg.Root, state); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Started task %s\nWorkspace: %s\nInstructions: %s\n", task.ID, task.Workspace, task.Instructions)
			return nil
		},
	}
}
