package checks

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

type Options struct {
	Now       func() time.Time
	AssumeYes bool
	CI        bool
	Output    io.Writer
}

func RunTask(root string, manifest *course.Manifest, state *progress.State, taskID string, opts Options) (*RunResult, error) {
	task, ok := manifest.TaskByID(taskID)
	if !ok {
		return nil, fmt.Errorf("task %s not found", taskID)
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	start := now().UTC()
	runID := strings.ReplaceAll(start.Format(time.RFC3339), ":", "-") + "-" + task.ID
	result := &RunResult{
		CheckRunID: runID,
		TaskID:     task.ID,
		Status:     StatusPassed,
		StartedAt:  start.Format(time.RFC3339),
	}
	for _, check := range task.Checks {
		if opts.Output != nil {
			fmt.Fprintf(opts.Output, "Running %s: %s\n", check.ID, check.Command)
		}
		checkResult := runCommandCheck(root, runID, check)
		result.Checks = append(result.Checks, checkResult)
		if checkResult.Status == StatusManual && result.Status == StatusPassed {
			result.Status = StatusManual
		}
		if checkResult.Status != StatusPassed && checkResult.Status != StatusManual {
			result.Status = StatusFailed
		}
	}
	finished := now().UTC()
	result.FinishedAt = finished.Format(time.RFC3339)
	result.DurationMS = finished.Sub(start).Milliseconds()
	if err := writeResult(root, result); err != nil {
		return nil, err
	}
	updateTaskState(state, task, result)
	if err := progress.Save(root, state); err != nil {
		return nil, err
	}
	return result, nil
}

func RunModule(root string, manifest *course.Manifest, state *progress.State, moduleID string, opts Options) ([]*RunResult, error) {
	module, ok := manifest.ModuleByID(moduleID)
	if !ok {
		return nil, fmt.Errorf("module %s not found", moduleID)
	}
	var results []*RunResult
	for _, task := range module.Tasks {
		if len(task.Checks) == 0 {
			continue
		}
		result, err := RunTask(root, manifest, state, task.ID, opts)
		if err != nil {
			return results, err
		}
		results = append(results, result)
	}
	return results, nil
}

func writeResult(root string, result *RunResult) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "progress", "check-runs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, result.CheckRunID+".json")
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func updateTaskState(state *progress.State, task course.Task, result *RunResult) {
	moduleState := state.Modules[task.ModuleID]
	taskState := moduleState.Tasks[task.ID]
	taskState.Attempts++
	taskState.LastCheckRun = result.CheckRunID
	switch result.Status {
	case StatusPassed:
		taskState.Status = progress.TaskCheckPassed
	case StatusManual:
		taskState.Status = progress.TaskMentorReview
	default:
		taskState.Status = progress.TaskCheckFailed
	}
	moduleState.Tasks[task.ID] = taskState
	state.Modules[task.ModuleID] = moduleState
}
