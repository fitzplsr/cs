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

func TestCreateBaseVaultWritesLessonNotes(t *testing.T) {
	root := newVaultLessonRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state := progress.NewState(manifest)

	if err := CreateBaseVault(root, manifest, state); err != nil {
		t.Fatalf("CreateBaseVault returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "vault", "03_Lessons", "W01-L01 Terminal and files.md"))
	if err != nil {
		t.Fatalf("lesson note was not written: %v", err)
	}
	for _, want := range []string{"type: lesson", "module: \"[[W01]]\"", "Lesson body"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("lesson note missing %q:\n%s", want, data)
		}
	}
}

func TestCreateModuleNoteLinksLessons(t *testing.T) {
	root := newVaultLessonRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state := progress.NewState(manifest)
	module := manifest.Modules[0]

	if err := CreateModuleNote(root, module, state.Modules[module.ID]); err != nil {
		t.Fatalf("CreateModuleNote returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "vault", "01_Modules", "W01.md"))
	if err != nil {
		t.Fatalf("module note was not written: %v", err)
	}
	if !strings.Contains(string(data), "[[W01-L01 Terminal and files]]") {
		t.Fatalf("module note missing lesson link:\n%s", data)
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

func newVaultLessonRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "course", "lessons", "W01"), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "course", "course.yml"), []byte(`course_id: cs-foundation-20w
version: 1
student:
  name: "Student"
  github: "student"
settings:
  weekly_hours: 20
  default_branch: main
  progress_branch_prefix: task/
modules:
  - id: W01
    title: "Linux, terminal, Git"
    week: 1
    status: available
    estimated_hours: 20
    goals:
      - "Use terminal"
    prerequisites: []
    lessons:
      - id: W01-L01
        title: "Terminal and files"
        path: "lessons/W01/01-terminal-and-files.md"
        estimated_minutes: 20
    resources: []
    tasks: []
`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "course", "lessons", "W01", "01-terminal-and-files.md"), []byte("# Terminal and files\n\nLesson body\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "course", "learning-lines.yml"), []byte("lines: []\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}
	return root
}
