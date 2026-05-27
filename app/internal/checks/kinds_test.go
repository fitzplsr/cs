package checks

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

func TestResolveCheckCommandUsesDefaultsForSupportedKinds(t *testing.T) {
	tests := []struct {
		name  string
		check course.Check
		want  string
	}{
		{name: "command", check: course.Check{Kind: "command", Command: "bash scripts/check.sh"}, want: "bash scripts/check.sh"},
		{name: "go", check: course.Check{Kind: "go"}, want: "go test ./..."},
		{name: "python", check: course.Check{Kind: "python"}, want: "pytest"},
		{name: "frontend", check: course.Check{Kind: "frontend"}, want: "npm test"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := resolveCheckCommand(tt.check)
			if !ok {
				t.Fatalf("resolveCheckCommand returned ok=false")
			}
			if got != tt.want {
				t.Fatalf("command = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestManualCheckCreatesEvidenceRequest(t *testing.T) {
	root := t.TempDir()
	result := runCommandCheck(root, "manual-run", course.Check{ID: "mentor-check", Kind: "manual"})

	if result.Status != StatusManual {
		t.Fatalf("status = %q, want %q", result.Status, StatusManual)
	}
	if result.StdoutPath == "" {
		t.Fatalf("StdoutPath is empty, want evidence request log")
	}
}

func TestManualCheckUpdatesTaskToMentorReview(t *testing.T) {
	state := &progress.State{Modules: map[string]progress.ModuleState{
		"W20": {Tasks: map[string]progress.TaskState{"W20-T01": {Status: progress.TaskTodo}}},
	}}
	task := course.Task{ID: "W20-T01", ModuleID: "W20"}
	result := &RunResult{TaskID: task.ID, CheckRunID: "manual-run", Status: StatusManual}

	updateTaskState(state, task, result)

	got := state.Modules["W20"].Tasks["W20-T01"].Status
	if got != progress.TaskMentorReview {
		t.Fatalf("task status = %q, want %q", got, progress.TaskMentorReview)
	}
}

func TestRunTaskManualCheckSetsMentorReview(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "course"), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "course", "course.yml"), []byte(`course_id: manual-course
version: 1
modules:
  - id: W20
    title: "Manual module"
    week: 20
    tasks:
      - id: W20-T01
        title: "Manual task"
        workspace: "workspace/manual"
        checks:
          - id: manual-review
            kind: manual
`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state := &progress.State{CourseID: "manual-course", Modules: map[string]progress.ModuleState{
		"W20": {Status: progress.ModuleActive, Tasks: map[string]progress.TaskState{"W20-T01": {Status: progress.TaskTodo}}},
	}}

	result, err := RunTask(root, manifest, state, "W20-T01", Options{Now: func() time.Time {
		return time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	}})
	if err != nil {
		t.Fatalf("RunTask returned error: %v", err)
	}
	if result.Status != StatusManual {
		t.Fatalf("result status = %q, want %q", result.Status, StatusManual)
	}
	if state.Modules["W20"].Tasks["W20-T01"].Status != progress.TaskMentorReview {
		t.Fatalf("task status = %q, want %q", state.Modules["W20"].Tasks["W20-T01"].Status, progress.TaskMentorReview)
	}
}
