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

func TestCheckChangedRunsChecksForPathList(t *testing.T) {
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
		return time.Date(2026, 6, 3, 18, 22, 1, 0, time.UTC)
	}}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"check", "changed", "--paths", "workspace/linux/w01-dir-analyzer/analyze.sh", "--yes", "--ci"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("check changed returned error: %v", err)
	}
	if got := stdout.String(); !strings.Contains(got, "W01-T01 passed") {
		t.Fatalf("stdout = %q", got)
	}
}
