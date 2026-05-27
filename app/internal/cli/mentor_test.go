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

func TestMentorApplyReviewCommand(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"mentor", "apply-review", "W01", "--status", "accepted", "--score", "13"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("mentor apply-review returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "Applied mentor review W01 accepted 13") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
