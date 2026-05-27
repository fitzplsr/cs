package course

import (
	"testing"

	"cs-progress-tracker/app/internal/testkit"
)

func TestLoadCourseManifest(t *testing.T) {
	root := testkit.NewCourseRepo(t)

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if manifest.CourseID != "cs-foundation-20w" {
		t.Fatalf("CourseID = %q", manifest.CourseID)
	}
	if got := len(manifest.Modules); got != 1 {
		t.Fatalf("modules len = %d, want 1", got)
	}
	task, ok := manifest.TaskByID("W01-T01")
	if !ok {
		t.Fatalf("TaskByID did not find W01-T01")
	}
	if task.Workspace != "workspace/linux/w01-dir-analyzer" {
		t.Fatalf("Workspace = %q", task.Workspace)
	}
	if task.Checks[0].Command != "bash -lc 'echo checked'" {
		t.Fatalf("Command = %q", task.Checks[0].Command)
	}
}
