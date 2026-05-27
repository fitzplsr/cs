package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestGenerateWeekReportWritesMarkdown(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}

	path, err := GenerateWeek(root, manifest, state, "W01")
	if err != nil {
		t.Fatalf("GenerateWeek returned error: %v", err)
	}
	if path != filepath.Join(root, "progress", "weekly-reports", "W01.md") {
		t.Fatalf("path = %q", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("report was not written: %v", err)
	}
	if text := string(data); !strings.Contains(text, "# Weekly report W01") || !strings.Contains(text, "W01-T01") {
		t.Fatalf("report = %q", text)
	}
}
