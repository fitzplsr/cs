package cli

import (
	"fmt"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/vault"
	"github.com/spf13/cobra"
)

func newModuleCommand(cfg *app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "module", Short: "Work with course modules"}
	cmd.AddCommand(newModuleListCommand(cfg))
	cmd.AddCommand(newModuleStartCommand(cfg))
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

func newModuleStartCommand(cfg *app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "start MODULE_ID",
		Short: "Start a course module",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			moduleID := args[0]
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			module, ok := manifest.ModuleByID(moduleID)
			if !ok {
				return fmt.Errorf("module %s not found", moduleID)
			}
			for _, prereq := range module.Prerequisites {
				prereqState := state.Modules[prereq]
				if prereqState.Status != progress.ModuleAccepted {
					return fmt.Errorf("module %s prerequisite %s is not accepted", moduleID, prereq)
				}
			}
			started := cfg.Now().UTC().Format(time.RFC3339)
			moduleState := state.Modules[moduleID]
			moduleState.Status = progress.ModuleActive
			moduleState.StartedAt = &started
			state.Modules[moduleID] = moduleState
			state.CurrentModule = moduleID
			if err := vault.CreateModuleNote(cfg.Root, module, moduleState); err != nil {
				return err
			}
			for _, task := range module.Tasks {
				if err := vault.CreateTaskNote(cfg.Root, task); err != nil {
					return err
				}
			}
			if err := progress.Save(cfg.Root, state); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Started module %s\n", moduleID)
			fmt.Fprintf(cmd.OutOrStdout(), "Create branch with: csctl git branch-task %s\n", moduleID)
			return nil
		},
	}
}
