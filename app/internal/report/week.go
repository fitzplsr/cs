package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

func GenerateWeek(root string, manifest *course.Manifest, state *progress.State, moduleID string) (string, error) {
	module, ok := manifest.ModuleByID(moduleID)
	if !ok {
		return "", fmt.Errorf("module %s not found", moduleID)
	}
	moduleState := state.Modules[moduleID]
	var taskLines []string
	for _, task := range module.Tasks {
		taskState := moduleState.Tasks[task.ID]
		taskLines = append(taskLines, fmt.Sprintf("- %s %s: `%s`, attempts=%d, last_check=%s", task.ID, task.Title, taskState.Status, taskState.Attempts, taskState.LastCheckRun))
	}
	content := fmt.Sprintf(`# Weekly report %s

## Что сделано

%s

## Какие проверки пройдены

%s

## Какие PR

- PR URL: not submitted

## Вопросы ментору

-

## Self-review

- Что получилось:
- Что было сложно:
- Что повторить:

## Score draft

- theory: 0
- practice: 0
- engineering: 0
`, moduleID, strings.Join(taskLines, "\n"), strings.Join(taskLines, "\n"))
	path := filepath.Join(root, "progress", "weekly-reports", moduleID+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(content), 0o644)
}
