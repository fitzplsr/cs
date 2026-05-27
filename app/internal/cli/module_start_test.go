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

func TestModuleStartActivatesModuleAndCreatesNotes(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: func() time.Time {
		return time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	}}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"module", "start", "W01"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("module start returned error: %v", err)
	}

	state, err := progress.Load(root)
	if err != nil {
		t.Fatalf("progress.Load returned error: %v", err)
	}
	if state.Modules["W01"].Status != progress.ModuleActive {
		t.Fatalf("W01 status = %q", state.Modules["W01"].Status)
	}
	data, err := os.ReadFile(filepath.Join(root, "vault", "01_Modules", "W01.md"))
	if err != nil {
		t.Fatalf("module note was not created: %v", err)
	}
	if !strings.Contains(string(data), "type: module") || !strings.Contains(string(data), "[[W01-T01 Directory analyzer bash script]]") {
		t.Fatalf("module note content = %q", string(data))
	}
	taskNote, err := os.ReadFile(filepath.Join(root, "vault", "02_Tasks", "W01-T01 Directory analyzer bash script.md"))
	if err != nil {
		t.Fatalf("task note was not created during module start: %v", err)
	}
	if !strings.Contains(string(taskNote), "Write a bash script") {
		t.Fatalf("task note content = %q", string(taskNote))
	}
}
