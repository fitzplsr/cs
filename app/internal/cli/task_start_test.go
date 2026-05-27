package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestTaskStartCreatesWorkspaceNoteAndUpdatesState(t *testing.T) {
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
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"task", "start", "W01-T01"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("task start returned error: %v", err)
	}

	state, err = progress.Load(root)
	if err != nil {
		t.Fatalf("progress.Load returned error: %v", err)
	}
	if state.Modules["W01"].Tasks["W01-T01"].Status != progress.TaskInProgress {
		t.Fatalf("task status = %q", state.Modules["W01"].Tasks["W01-T01"].Status)
	}
	if _, err := os.Stat(filepath.Join(root, "workspace", "linux", "w01-dir-analyzer")); err != nil {
		t.Fatalf("workspace was not created: %v", err)
	}
	note, err := os.ReadFile(filepath.Join(root, "vault", "02_Tasks", "W01-T01 Directory analyzer bash script.md"))
	if err != nil {
		t.Fatalf("task note was not created: %v", err)
	}
	if !strings.Contains(string(note), "Write a bash script") {
		t.Fatalf("task note = %q", string(note))
	}
	if !strings.Contains(stdout.String(), "workspace/linux/w01-dir-analyzer") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
