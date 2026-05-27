package progress

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/testkit"
)

func TestLoadOrInitCreatesStateFromManifest(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)

	state, created, err := LoadOrInit(root, manifest, now)
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	if !created {
		t.Fatalf("created = false, want true")
	}
	if state.CourseID != "cs-foundation-20w" {
		t.Fatalf("CourseID = %q", state.CourseID)
	}
	if state.CurrentModule != "W01" {
		t.Fatalf("CurrentModule = %q", state.CurrentModule)
	}
	if state.Modules["W01"].Status != ModuleAvailable {
		t.Fatalf("W01 status = %q", state.Modules["W01"].Status)
	}
	if state.Modules["W01"].Tasks["W01-T01"].Status != TaskTodo {
		t.Fatalf("W01-T01 status = %q", state.Modules["W01"].Tasks["W01-T01"].Status)
	}
	if _, err := os.Stat(filepath.Join(root, "progress", "state.yml")); err != nil {
		t.Fatalf("state.yml was not written: %v", err)
	}
}
