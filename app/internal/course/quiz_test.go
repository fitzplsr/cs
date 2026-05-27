package course

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPublicAndEvaluateQuiz(t *testing.T) {
	root := newLessonQuizRoot(t)
	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	quizRef := manifest.Modules[0].Quizzes[0]

	quiz, err := LoadQuiz(root, quizRef)
	if err != nil {
		t.Fatalf("LoadQuiz returned error: %v", err)
	}
	if quiz.ID != "W01-Q01" || len(quiz.Questions) != 2 {
		t.Fatalf("quiz = %#v", quiz)
	}

	publicQuiz := PublicQuiz(quiz)
	data, err := json.Marshal(publicQuiz)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if string(data) == "" || containsJSONField(data, "answer") {
		t.Fatalf("public quiz leaks answers: %s", data)
	}

	result := EvaluateQuiz(quiz, QuizSubmission{Answers: map[string]string{
		"q1": "b",
		"q2": "b",
	}})
	if result.Score != 1 || result.Total != 2 || result.Passed {
		t.Fatalf("result = %#v", result)
	}
	if len(result.Answers) != 2 || !result.Answers[0].Correct || result.Answers[1].Correct {
		t.Fatalf("answer results = %#v", result.Answers)
	}
}

func TestSaveQuizResultWritesProgressFile(t *testing.T) {
	root := newLessonQuizRoot(t)
	result := QuizResult{
		QuizID: "W01-Q01",
		Score:  2,
		Total:  2,
		Passed: true,
	}

	path, err := SaveQuizResult(root, result)
	if err != nil {
		t.Fatalf("SaveQuizResult returned error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("quiz result was not written: %v", err)
	}
	if !containsJSONField(data, "quiz_id") || !containsJSONField(data, "submitted_at") {
		t.Fatalf("quiz result missing expected fields: %s", data)
	}
}

func newLessonQuizRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	mkdirAll(t, filepath.Join(root, "course", "lessons", "W01"))
	mkdirAll(t, filepath.Join(root, "course", "quizzes"))
	writeFile(t, filepath.Join(root, "course", "course.yml"), `course_id: cs-foundation-20w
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
    title: "Linux, терминал, Git"
    week: 1
    status: available
    estimated_hours: 20
    goals:
      - "Работать с терминалом"
    prerequisites: []
    lessons:
      - id: W01-L01
        title: "Терминал и файлы"
        path: "lessons/W01/01-terminal-and-files.md"
        estimated_minutes: 35
    quizzes:
      - id: W01-Q01
        title: "Проверка теории W01"
        path: "quizzes/W01-linux-git.yml"
        passing_score: 2
    resources: []
    tasks: []
`)
	writeFile(t, filepath.Join(root, "course", "lessons", "W01", "01-terminal-and-files.md"), "# Терминал и файлы\n\nОсновной материал W01.\n")
	writeFile(t, filepath.Join(root, "course", "quizzes", "W01-linux-git.yml"), `id: W01-Q01
module_id: W01
title: "Проверка теории W01"
passing_score: 2
questions:
  - id: q1
    prompt: "Что попадает в commit?"
    type: single_choice
    options:
      - id: a
        text: "Все файлы рабочей директории"
      - id: b
        text: "Снимок index"
    answer: b
    explanation: "Commit фиксирует подготовленный index."
  - id: q2
    prompt: "Что показывает git status?"
    type: single_choice
    options:
      - id: a
        text: "Состояние working tree и index"
      - id: b
        text: "Только историю коммитов"
    answer: a
    explanation: "git status показывает изменения в working tree и index."
`)
	return root
}

func mkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) returned error: %v", path, err)
	}
}

func containsJSONField(data []byte, field string) bool {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return false
	}
	return jsonContainsField(value, field)
}

func jsonContainsField(value any, field string) bool {
	switch typed := value.(type) {
	case map[string]any:
		for key, nested := range typed {
			if key == field {
				return true
			}
			if jsonContainsField(nested, field) {
				return true
			}
		}
	case []any:
		for _, nested := range typed {
			if jsonContainsField(nested, field) {
				return true
			}
		}
	}
	return false
}
