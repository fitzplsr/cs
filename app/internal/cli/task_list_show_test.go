package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestTaskListShowsTasksAndStatuses(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cmd := NewRoot(app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now})
	cmd.SetArgs([]string{"task", "list", "--module", "W01"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("task list returned error: %v", err)
	}
	for _, want := range []string{"W01-T01", "Directory analyzer bash script", "todo"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout = %q, want %q", stdout.String(), want)
		}
	}
}

func TestTaskShowPrintsInstructionsAndChecks(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	var stdout bytes.Buffer
	cmd := NewRoot(app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now})
	cmd.SetArgs([]string{"task", "show", "W01-T01"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("task show returned error: %v", err)
	}
	for _, want := range []string{"W01-T01", "Write a bash script", "bash -lc 'echo checked'"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout = %q, want %q", stdout.String(), want)
		}
	}
}
