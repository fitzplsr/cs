package vault

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestCreateDashboardWritesObsidianMarkdown(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state := progress.NewState(manifest)

	if err := CreateBaseVault(root, manifest, state); err != nil {
		t.Fatalf("CreateBaseVault returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "vault", "00_Dashboard", "Course Dashboard.md"))
	if err != nil {
		t.Fatalf("dashboard was not written: %v", err)
	}
	if text := string(data); !strings.Contains(text, "course_id: cs-foundation-20w") || !strings.Contains(text, "# CS Course Dashboard") {
		t.Fatalf("dashboard content = %q", text)
	}
}
