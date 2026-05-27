package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cs-progress-tracker/app/internal/course"
)

func CreateLearningLineNotes(root string, lines *course.LearningLines) error {
	if lines == nil || len(lines.Lines) == 0 {
		return nil
	}
	dir := filepath.Join(root, "vault", "10_Learning_Lines")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, line := range lines.Lines {
		var nodes []string
		for _, node := range line.Nodes {
			nodes = append(nodes, learningLineNodeMarkdown(node))
		}
		content := fmt.Sprintf(`---
type: learning_line
line_id: %s
---

# %s

## Темы

%s
`, line.ID, line.Title, strings.Join(nodes, "\n"))
		path := filepath.Join(dir, sanitizeNoteName(line.Title)+".md")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func learningLineNodeMarkdown(node course.LearningLineNode) string {
	var taskLinks []string
	for _, taskID := range node.TaskIDs {
		taskLinks = append(taskLinks, "[["+taskID+"]]")
	}
	if len(taskLinks) == 0 {
		taskLinks = append(taskLinks, "задачи не привязаны")
	}
	return fmt.Sprintf("- [[%s]] %s: %s", node.ModuleID, node.Title, strings.Join(taskLinks, ", "))
}

func sanitizeNoteName(title string) string {
	replacer := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "-", "?", "", "\"", "", "<", "", ">", "", "|", "-", "->", "-")
	name := replacer.Replace(title)
	for strings.Contains(name, "  ") {
		name = strings.ReplaceAll(name, "  ", " ")
	}
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}
	name = strings.TrimSpace(name)
	name = strings.Trim(name, "- ")
	return name
}
