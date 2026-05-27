package learner

import (
	"fmt"
	"os"
	"path/filepath"

	"cs-progress-tracker/app/internal/checks"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/report"
	"cs-progress-tracker/app/internal/vault"
)

type StartTaskResult struct {
	Task course.Task `json:"task"`
}

type ReportResult struct {
	Module course.Module `json:"module"`
	Path   string        `json:"path"`
}

type CheckTaskResult struct {
	Task   course.Task       `json:"task"`
	Result *checks.RunResult `json:"result"`
}

func StartTask(root string, manifest *course.Manifest, state *progress.State, taskID string) (*StartTaskResult, error) {
	task, ok := manifest.TaskByID(taskID)
	if !ok {
		return nil, fmt.Errorf("task %s not found", taskID)
	}
	moduleState := state.Modules[task.ModuleID]
	if moduleState.Status != progress.ModuleActive {
		return nil, fmt.Errorf("module %s is not active", task.ModuleID)
	}
	taskState := moduleState.Tasks[taskID]
	taskState.Status = progress.TaskInProgress
	moduleState.Tasks[taskID] = taskState
	state.Modules[task.ModuleID] = moduleState
	if err := os.MkdirAll(filepath.Join(root, task.Workspace), 0o755); err != nil {
		return nil, err
	}
	if err := vault.CreateTaskNote(root, task); err != nil {
		return nil, err
	}
	if err := progress.Save(root, state); err != nil {
		return nil, err
	}
	return &StartTaskResult{Task: task}, nil
}

func RunTaskCheck(root string, manifest *course.Manifest, state *progress.State, taskID string, opts checks.Options) (*CheckTaskResult, error) {
	task, ok := manifest.TaskByID(taskID)
	if !ok {
		return nil, fmt.Errorf("task %s not found", taskID)
	}
	result, err := checks.RunTask(root, manifest, state, taskID, opts)
	if err != nil {
		return nil, err
	}
	return &CheckTaskResult{Task: task, Result: result}, nil
}

func GenerateWeekReport(root string, manifest *course.Manifest, state *progress.State, moduleID string) (*ReportResult, error) {
	module, ok := manifest.ModuleByID(moduleID)
	if !ok {
		return nil, fmt.Errorf("module %s not found", moduleID)
	}
	path, err := report.GenerateWeek(root, manifest, state, moduleID)
	if err != nil {
		return nil, err
	}
	return &ReportResult{Module: module, Path: path}, nil
}
