package vault

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cs-progress-tracker/app/internal/course"
)

func TestAppendTaskCommentCreatesStableRussianSection(t *testing.T) {
	root := t.TempDir()
	task := course.Task{ID: "W01-T02", Title: "Git branching exercise", ModuleID: "W01", Workspace: "workspace/linux/w01-git-branching"}
	if err := CreateTaskNote(root, task); err != nil {
		t.Fatalf("CreateTaskNote returned error: %v", err)
	}

	path, err := AppendTaskComment(root, task, "Путаю index и commit")
	if err != nil {
		t.Fatalf("AppendTaskComment returned error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	body := string(data)
	for _, want := range []string{"## Комментарии", "- Путаю index и commit", "[[W01]]"} {
		if !strings.Contains(body, want) {
			t.Fatalf("task note missing %q:\n%s", want, body)
		}
	}
}

func TestAppendTaskSourceAddsPersonalSource(t *testing.T) {
	root := t.TempDir()
	task := course.Task{ID: "W01-T02", Title: "Git branching exercise", ModuleID: "W01", Workspace: "workspace/linux/w01-git-branching"}
	if err := CreateTaskNote(root, task); err != nil {
		t.Fatalf("CreateTaskNote returned error: %v", err)
	}

	path, err := AppendTaskSource(root, task, SourceInput{Title: "Pro Git", URL: "https://git-scm.com/book/ru/v2", Note: "Перечитать ветвление"})
	if err != nil {
		t.Fatalf("AppendTaskSource returned error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	body := string(data)
	for _, want := range []string{"## Личные источники", "[Pro Git](https://git-scm.com/book/ru/v2)", "Перечитать ветвление"} {
		if !strings.Contains(body, want) {
			t.Fatalf("task note missing %q:\n%s", want, body)
		}
	}
}

func TestCreateTaskNoteHasObsidianSections(t *testing.T) {
	root := t.TempDir()
	task := course.Task{ID: "W01-T02", Title: "Git branching exercise", ModuleID: "W01", Workspace: "workspace/linux/w01-git-branching"}
	if err := CreateTaskNote(root, task); err != nil {
		t.Fatalf("CreateTaskNote returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "vault/02_Tasks/W01-T02 Git branching exercise.md"))
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	for _, want := range []string{"module: \"[[W01]]\"", "## Комментарии", "## Личные источники", "## Связанные темы", "## Следующие шаги"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("task note missing %q:\n%s", want, data)
		}
	}
}
