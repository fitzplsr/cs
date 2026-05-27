package learner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestStartTaskCreatesWorkspaceNoteAndUpdatesState(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	moduleState := state.Modules["W01"]
	moduleState.Status = progress.ModuleActive
	state.Modules["W01"] = moduleState
	if err := progress.Save(root, state); err != nil {
		t.Fatalf("progress.Save returned error: %v", err)
	}

	result, err := StartTask(root, manifest, state, "W01-T01")
	if err != nil {
		t.Fatalf("StartTask returned error: %v", err)
	}

	if result.Task.ID != "W01-T01" {
		t.Fatalf("task id = %q, want W01-T01", result.Task.ID)
	}
	if got := state.Modules["W01"].Tasks["W01-T01"].Status; got != progress.TaskInProgress {
		t.Fatalf("task status = %q, want %q", got, progress.TaskInProgress)
	}
	if _, err := os.Stat(filepath.Join(root, "workspace/linux/w01-dir-analyzer")); err != nil {
		t.Fatalf("workspace missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "vault/02_Tasks/W01-T01 Directory analyzer bash script.md")); err != nil {
		t.Fatalf("task note missing: %v", err)
	}
}

func TestGenerateWeekReportReturnsPath(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}

	result, err := GenerateWeekReport(root, manifest, state, "W01")
	if err != nil {
		t.Fatalf("GenerateWeekReport returned error: %v", err)
	}

	if result.Module.ID != "W01" {
		t.Fatalf("module id = %q, want W01", result.Module.ID)
	}
	if _, err := os.Stat(result.Path); err != nil {
		t.Fatalf("report path missing: %v", err)
	}
}
