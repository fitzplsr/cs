package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

const emptyListItem = "-"

func CreateBaseVault(root string, manifest *course.Manifest, state *progress.State) error {
	dirs := []string{
		"vault/00_Dashboard",
		"vault/01_Modules",
		"vault/02_Tasks",
		"vault/03_Projects",
		"vault/04_Knowledge_Base",
		"vault/05_Checkpoints",
		"vault/06_Algorithms",
		"vault/07_Math",
		"vault/08_System_Design",
		"vault/09_Reviews",
		"vault/10_Learning_Lines",
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}

	content := fmt.Sprintf(`---
type: dashboard
course_id: %s
current_module: %s
---

# CS Course Dashboard

## Current module

- %s

## Modules

%s
`, manifest.CourseID, state.CurrentModule, state.CurrentModule, moduleLinks(manifest))
	path := filepath.Join(root, "vault", "00_Dashboard", "Course Dashboard.md")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return err
	}
	lines, err := course.LoadLearningLines(root)
	if err != nil {
		return err
	}
	return CreateLearningLineNotes(root, lines)
}

func moduleLinks(manifest *course.Manifest) string {
	var lines []string
	for _, module := range manifest.Modules {
		lines = append(lines, fmt.Sprintf("- [[%s]] %s", module.ID, module.Title))
	}
	return strings.Join(lines, "\n")
}

func CreateModuleNote(root string, module course.Module, moduleState progress.ModuleState) error {
	var taskLines []string
	for _, task := range module.Tasks {
		taskLines = append(taskLines, fmt.Sprintf("- [ ] [[%s %s]]", task.ID, task.Title))
	}
	content := fmt.Sprintf(`---
type: module
module_id: %s
status: %s
week: %d
topic: %s
score: null
mentor_review: pending
---

# %s - %s

## Goals

%s

## Tasks

%s

## Questions for mentor

-

## Retrospective

- What I understood:
- What was hard:
- What I will repeat:
`, module.ID, moduleState.Status, module.Week, strings.ToLower(module.ID), module.ID, module.Title, checkboxLines(module.Goals), strings.Join(taskLines, "\n"))
	path := filepath.Join(root, "vault", "01_Modules", module.ID+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func checkboxLines(items []string) string {
	var lines []string
	for _, item := range items {
		lines = append(lines, "- [ ] "+item)
	}
	return strings.Join(lines, "\n")
}

func CreateTaskNote(root string, task course.Task) error {
	var evidence []string
	for _, item := range task.Evidence {
		evidence = append(evidence, "- [ ] `"+item.Path+"`")
	}
	if len(evidence) == 0 {
		evidence = append(evidence, emptyListItem)
	}
	var checkLines []string
	for _, check := range task.Checks {
		checkLines = append(checkLines, fmt.Sprintf("- `%s` (%s): `%s`", check.ID, check.Kind, check.Command))
	}
	if len(checkLines) == 0 {
		checkLines = append(checkLines, emptyListItem)
	}
	content := fmt.Sprintf(`---
type: task
task_id: %s
module_id: %s
module: "[[%s]]"
status: in_progress
difficulty: %s
---

# %s %s

## Instructions

%s

## Workspace

`+"`%s`"+`

## Evidence

%s

## Checks

%s

## Notes

## Комментарии

## Личные источники

## Связанные темы

## Следующие шаги

`, task.ID, task.ModuleID, task.ModuleID, task.Difficulty, task.ID, task.Title, task.Instructions, task.Workspace, strings.Join(evidence, "\n"), strings.Join(checkLines, "\n"))
	path := taskNotePath(root, task)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func taskNotePath(root string, task course.Task) string {
	return filepath.Join(root, "vault", "02_Tasks", task.ID+" "+task.Title+".md")
}

func CreateConceptNote(root string, title string, topic string) (string, error) {
	content := fmt.Sprintf(`---
type: concept
topic: %s
status: learning
review_level: 1
last_review: null
next_review: null
---

# %s

## Simple explanation

## Details

## Examples

## Related

`, topic, title)
	path := filepath.Join(root, "vault", "04_Knowledge_Base", title+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(content), 0o644)
}
