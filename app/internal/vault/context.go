package vault

import (
	"fmt"
	"os"
	"strings"

	"cs-progress-tracker/app/internal/course"
)

type SourceInput struct {
	Title string
	URL   string
	Note  string
}

func AppendTaskComment(root string, task course.Task, text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", fmt.Errorf("comment text is required")
	}
	return appendToSection(taskNotePath(root, task), "## Комментарии", "- "+text)
}

func AppendTaskSource(root string, task course.Task, input SourceInput) (string, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return "", fmt.Errorf("source title is required")
	}
	line := "- " + title
	if url := strings.TrimSpace(input.URL); url != "" {
		line = fmt.Sprintf("- [%s](%s)", title, url)
	}
	if note := strings.TrimSpace(input.Note); note != "" {
		line += " - " + note
	}
	return appendToSection(taskNotePath(root, task), "## Личные источники", line)
}

func AppendTaskRelatedTopic(root string, task course.Task, title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", fmt.Errorf("related topic title is required")
	}
	return appendToSection(taskNotePath(root, task), "## Связанные темы", "- [["+title+"]]")
}

func appendToSection(path string, heading string, line string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	content := string(data)
	if !strings.Contains(content, heading) {
		content = strings.TrimRight(content, "\n") + "\n\n" + heading + "\n\n"
	}
	insertAt, err := sectionInsertPosition(content, heading)
	if err != nil {
		return "", err
	}
	content = content[:insertAt] + line + "\n" + content[insertAt:]
	return path, os.WriteFile(path, []byte(content), 0o644)
}

func sectionInsertPosition(content string, heading string) (int, error) {
	marker := heading + "\n"
	index := strings.Index(content, marker)
	if index < 0 {
		return 0, fmt.Errorf("section %s not found", heading)
	}
	insertAt := index + len(marker)
	for insertAt < len(content) && content[insertAt] == '\n' {
		insertAt++
	}
	return insertAt, nil
}
