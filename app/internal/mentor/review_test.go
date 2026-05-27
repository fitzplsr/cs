package mentor

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestApplyReviewWritesReviewAndUpdatesState(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}

	if err := ApplyReview(root, state, Review{ModuleID: "W01", Status: "accepted", Score: 13}); err != nil {
		t.Fatalf("ApplyReview returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "progress", "mentor-reviews", "W01.yml")); err != nil {
		t.Fatalf("mentor review was not written: %v", err)
	}
	if state.Modules["W01"].Status != progress.ModuleAccepted {
		t.Fatalf("module status = %q", state.Modules["W01"].Status)
	}
	if *state.Modules["W01"].Score != 13 {
		t.Fatalf("score = %d", *state.Modules["W01"].Score)
	}
}
