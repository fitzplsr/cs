package checks

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestRunTaskCommandCheckWritesResultAndUpdatesState(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	now := time.Date(2026, 6, 3, 18, 22, 1, 0, time.UTC)

	result, err := RunTask(root, manifest, state, "W01-T01", Options{Now: func() time.Time { return now }, AssumeYes: true})
	if err != nil {
		t.Fatalf("RunTask returned error: %v", err)
	}
	if result.Status != StatusPassed {
		t.Fatalf("status = %q", result.Status)
	}
	if result.CheckRunID != "2026-06-03T18-22-01Z-W01-T01" {
		t.Fatalf("CheckRunID = %q", result.CheckRunID)
	}
	if _, err := os.Stat(filepath.Join(root, "progress", "check-runs", "2026-06-03T18-22-01Z-W01-T01.json")); err != nil {
		t.Fatalf("check result json was not written: %v", err)
	}
	if state.Modules["W01"].Tasks["W01-T01"].Status != progress.TaskCheckPassed {
		t.Fatalf("task status = %q", state.Modules["W01"].Tasks["W01-T01"].Status)
	}
	if state.Modules["W01"].Tasks["W01-T01"].Attempts != 1 {
		t.Fatalf("attempts = %d", state.Modules["W01"].Tasks["W01-T01"].Attempts)
	}
}
