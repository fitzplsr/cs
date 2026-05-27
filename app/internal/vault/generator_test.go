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

func TestCreateLearningLineNotesWritesObsidianMarkdown(t *testing.T) {
	root := t.TempDir()
	lines := &course.LearningLines{Lines: []course.LearningLine{
		{
			ID:    "git-to-delivery",
			Title: "Git -> PR -> CI/CD",
			Nodes: []course.LearningLineNode{
				{ID: "git-basics", Title: "Working tree, index, commit", ModuleID: "W01", TaskIDs: []string{"W01-T02"}},
				{ID: "ci", Title: "CI checks", ModuleID: "W19", TaskIDs: []string{"W19-T01"}},
			},
		},
	}}

	if err := CreateLearningLineNotes(root, lines); err != nil {
		t.Fatalf("CreateLearningLineNotes returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "vault", "10_Learning_Lines", "Git - PR - CI-CD.md"))
	if err != nil {
		t.Fatalf("learning line note was not written: %v", err)
	}
	for _, want := range []string{"type: learning_line", "[[W01]]", "[[W01-T02]]", "[[W19]]"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("learning line note missing %q:\n%s", want, data)
		}
	}
}
