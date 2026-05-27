package course

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"cs-progress-tracker/app/internal/testkit"
)

func TestLoadCourseManifest(t *testing.T) {
	root := testkit.NewCourseRepo(t)

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if manifest.CourseID != "cs-foundation-20w" {
		t.Fatalf("CourseID = %q", manifest.CourseID)
	}
	if got := len(manifest.Modules); got != 1 {
		t.Fatalf("modules len = %d, want 1", got)
	}
	task, ok := manifest.TaskByID("W01-T01")
	if !ok {
		t.Fatalf("TaskByID did not find W01-T01")
	}
	if task.Workspace != "workspace/linux/w01-dir-analyzer" {
		t.Fatalf("Workspace = %q", task.Workspace)
	}
	if task.Checks[0].Command != "bash -lc 'echo checked'" {
		t.Fatalf("Command = %q", task.Checks[0].Command)
	}
}

func TestRepositoryW01ContentIsSelfContained(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	module, ok := manifest.ModuleByID("W01")
	if !ok {
		t.Fatalf("W01 module not found")
	}
	if got := len(module.Lessons); got < 5 {
		t.Fatalf("W01 lessons len = %d, want at least 5", got)
	}
	if got := len(module.Quizzes); got < 1 {
		t.Fatalf("W01 quizzes len = %d, want at least 1", got)
	}
	for _, lesson := range module.Lessons {
		content, err := LoadLessonContent(root, lesson)
		if err != nil {
			t.Fatalf("LoadLessonContent(%s) returned error: %v", lesson.ID, err)
		}
		if !strings.Contains(content, "##") || len(content) < 1200 {
			t.Fatalf("lesson %s looks too thin", lesson.ID)
		}
		for _, forbidden := range []string{"`rg", "ripgrep"} {
			if strings.Contains(content, forbidden) {
				t.Fatalf("lesson %s should teach grep/find baseline before optional tools; found %q", lesson.ID, forbidden)
			}
		}
		for _, required := range []string{"## Что сделать руками", "## Проверь себя", "## Связь с практикой"} {
			if !strings.Contains(content, required) {
				t.Fatalf("lesson %s missing required section %q", lesson.ID, required)
			}
		}
	}
	firstLesson, err := LoadLessonContent(root, module.Lessons[0])
	if err != nil {
		t.Fatalf("LoadLessonContent(%s) returned error: %v", module.Lessons[0].ID, err)
	}
	for _, required := range []string{"prompt", "домаш", "`cd", "`grep`"} {
		if !strings.Contains(firstLesson, required) {
			t.Fatalf("first W01 lesson must be beginner-friendly and grep-first; missing %q", required)
		}
	}
	for _, required := range []string{"Ctrl+Alt+T", "`rm`", "`rm -rf /`", "`sudo`", "`apt`", "пакетн"} {
		if !strings.Contains(firstLesson, required) {
			t.Fatalf("first W01 lesson must cover terminal shortcuts, deletion safety, sudo and package managers; missing %q", required)
		}
	}
	agentsData, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	for _, required := range []string{"Lesson Authoring Guidelines", "Assume first contact with the topic", "Use community-standard baseline tools first", "grep before rg", "Highlight practical lifehacks", "Warn explicitly about destructive commands", "sudo and package managers"} {
		if !strings.Contains(string(agentsData), required) {
			t.Fatalf("AGENTS.md missing lesson rule %q", required)
		}
	}
	quiz, err := LoadQuiz(root, module.Quizzes[0])
	if err != nil {
		t.Fatalf("LoadQuiz returned error: %v", err)
	}
	if quiz.PassingScore != module.Quizzes[0].PassingScore {
		t.Fatalf("quiz passing score %d does not match module ref %d", quiz.PassingScore, module.Quizzes[0].PassingScore)
	}
	if len(quiz.Questions) < 12 {
		t.Fatalf("quiz questions len = %d, want at least 12", len(quiz.Questions))
	}
	quizText := quizSearchText(quiz)
	for _, required := range []string{"`rm -rf /`", "`sudo`", "`apt`", "пакетн"} {
		if !strings.Contains(quizText, required) {
			t.Fatalf("W01 quiz must cover terminal safety, sudo and package managers; missing %q", required)
		}
	}
	task, ok := manifest.TaskByID("W01-T02")
	if !ok {
		t.Fatalf("W01-T02 not found")
	}
	if strings.Contains(task.Instructions, "git-exercise.md") {
		t.Fatalf("W01-T02 still asks for git-exercise.md")
	}
	if !strings.Contains(task.Instructions, "workspace/linux/w01-git-branching/repo") {
		t.Fatalf("W01-T02 does not require a real repo: %s", task.Instructions)
	}
	for _, required := range []string{"Topic Update Workflow", "course/modules/", "course/lessons/", "course/quizzes/", "scripts/checks/", "workspace/", "course/learning-lines.yml", "make verify"} {
		if !strings.Contains(string(agentsData), required) {
			t.Fatalf("AGENTS.md missing topic workflow rule %q", required)
		}
	}
}

func TestRepositoryW00SetupIsSelfContained(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	module, ok := manifest.ModuleByID("W00")
	if !ok {
		t.Fatalf("W00 module not found")
	}
	if got := len(module.Lessons); got < 1 {
		t.Fatalf("W00 lessons len = %d, want at least 1", got)
	}
	if got := len(module.Quizzes); got != 0 {
		t.Fatalf("W00 quizzes len = %d, want 0 because setup is verified automatically", got)
	}
	lesson, err := LoadLessonContent(root, module.Lessons[0])
	if err != nil {
		t.Fatalf("LoadLessonContent(%s) returned error: %v", module.Lessons[0].ID, err)
	}
	for _, required := range []string{"Linux", "GitHub", "SSH", "Docker", "Docker Compose", "Go и Node", "не нужно устанавливать", "make docker-csctl", "module start W00", "task start W00-T01", "автоматическая проверка", "http://10.0.4.115:8080"} {
		if !strings.Contains(lesson, required) {
			t.Fatalf("W00 lesson must explain Docker-first setup and first task flow; missing %q", required)
		}
	}
	task, ok := manifest.TaskByID("W00-T01")
	if !ok {
		t.Fatalf("W00-T01 not found")
	}
	for _, required := range []string{"Docker", "GitHub", "SSH", "автоматическую проверку", "make docker-csctl"} {
		if !strings.Contains(task.Instructions, required) {
			t.Fatalf("W00-T01 instructions missing %q", required)
		}
	}
	if len(task.Evidence) != 0 {
		t.Fatalf("W00-T01 should be verified by automated checks, not Markdown evidence: %#v", task.Evidence)
	}
	for _, outdated := range []string{"Создай файл", "environment.md", "How I learn CS.md", "Запиши туда", "версии `git`, `go`, `python3`, `node`, `npm`, `docker`", "./app/bin/csctl"} {
		if strings.Contains(task.Instructions, outdated) {
			t.Fatalf("W00-T01 instructions still use outdated setup wording %q", outdated)
		}
	}
	readmeData, err := os.ReadFile(filepath.Join(root, "workspace", "setup", "w00-environment", "README.md"))
	if err != nil {
		t.Fatalf("read W00 workspace README: %v", err)
	}
	readme := string(readmeData)
	for _, required := range []string{"make docker-csctl", "Docker", "GitHub", "SSH", "автоматическая проверка"} {
		if !strings.Contains(readme, required) {
			t.Fatalf("W00 workspace README missing %q", required)
		}
	}
	for _, outdated := range []string{"./app/bin/csctl", "environment.md", "How I learn CS.md", "Создай файл"} {
		if strings.Contains(readme, outdated) {
			t.Fatalf("W00 workspace README still uses outdated manual flow %q", outdated)
		}
	}
}

func TestRepositoryModuleStructureMatchesTwentyWeekPlan(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	planData, err := os.ReadFile(filepath.Join(root, "cs_20_week_course_plan_ru.md"))
	if err != nil {
		t.Fatalf("read course plan: %v", err)
	}
	planWeeks := parsePlanWeeks(string(planData))
	if len(planWeeks) != len(manifest.Modules) {
		t.Fatalf("plan weeks len = %d, modules len = %d", len(planWeeks), len(manifest.Modules))
	}
	for index, module := range manifest.Modules {
		if module.Week != index {
			t.Fatalf("module at index %d has week %d", index, module.Week)
		}
		if wantID := fmt.Sprintf("W%02d", index); module.ID != wantID {
			t.Fatalf("module at index %d has id %q, want %q", index, module.ID, wantID)
		}
		planTitle, ok := planWeeks[module.Week]
		if !ok {
			t.Fatalf("module %s has week %d missing from plan", module.ID, module.Week)
		}
		if module.Title != planTitle {
			t.Fatalf("module %s title = %q, plan title = %q", module.ID, module.Title, planTitle)
		}
	}
}

func TestRepositoryW02HasProgrammingLanguagesBridge(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	module, ok := manifest.ModuleByID("W02")
	if !ok {
		t.Fatalf("W02 module not found")
	}
	if got := len(module.Lessons); got < 1 {
		t.Fatalf("W02 lessons len = %d, want at least 1 bridge lesson before C++ tasks", got)
	}
	lesson, err := LoadLessonContent(root, module.Lessons[0])
	if err != nil {
		t.Fatalf("LoadLessonContent(%s) returned error: %v", module.Lessons[0].ID, err)
	}
	for _, required := range []string{"история языков", "машинный код", "компиля", "интерпрет", "низкоуровнев", "высокоуровнев", "C++", "Go", "Python", "JavaScript", "SQL", "почему C++", "## Что сделать руками", "## Проверь себя", "## Связь с практикой"} {
		if !strings.Contains(lesson, required) {
			t.Fatalf("W02 bridge lesson must explain language history, trade-offs and C++ choice; missing %q", required)
		}
	}
}

func TestRepositoryW02CppBasicsIsSelfContained(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	module, ok := manifest.ModuleByID("W02")
	if !ok {
		t.Fatalf("W02 module not found")
	}
	if got := len(module.Lessons); got < 4 {
		t.Fatalf("W02 lessons len = %d, want at least 4 self-contained lessons", got)
	}
	if got := len(module.Quizzes); got < 1 {
		t.Fatalf("W02 quizzes len = %d, want at least 1 UI theory quiz", got)
	}
	var lessonText strings.Builder
	for _, lesson := range module.Lessons {
		content, err := LoadLessonContent(root, lesson)
		if err != nil {
			t.Fatalf("LoadLessonContent(%s) returned error: %v", lesson.ID, err)
		}
		if !strings.Contains(content, "##") || len(content) < 1200 {
			t.Fatalf("lesson %s looks too thin", lesson.ID)
		}
		for _, required := range []string{"## Что сделать руками", "## Проверь себя", "## Связь с практикой"} {
			if !strings.Contains(content, required) {
				t.Fatalf("lesson %s missing required section %q", lesson.ID, required)
			}
		}
		lessonText.WriteString(content)
		lessonText.WriteString("\n")
	}
	fullLesson := lessonText.String()
	for _, required := range []string{"#include <iostream>", "int main", "std::cout", "std::cin", "double", "`if`", "`else`", "`for`", "`while`", "функц", "`return`", "деление на ноль", "`g++ -std=c++17", "`-Wall`", "`-Wextra`", "`-Wpedantic`", "`-Werror`", "линтер", "`clang-tidy`", "`cppcheck`", "статическ", "AddressSanitizer", "UndefinedBehaviorSanitizer", "`-fsanitize=address,undefined`", "утеч", "`new`", "`delete`", "RAII", "`std::vector`", "`std::string`"} {
		if !strings.Contains(fullLesson, required) {
			t.Fatalf("W02 self-contained lesson set missing %q", required)
		}
	}
	quiz, err := LoadQuiz(root, module.Quizzes[0])
	if err != nil {
		t.Fatalf("LoadQuiz returned error: %v", err)
	}
	if quiz.PassingScore != module.Quizzes[0].PassingScore {
		t.Fatalf("quiz passing score %d does not match module ref %d", quiz.PassingScore, module.Quizzes[0].PassingScore)
	}
	if len(quiz.Questions) < 12 {
		t.Fatalf("quiz questions len = %d, want at least 12", len(quiz.Questions))
	}
	quizText := quizSearchText(quiz)
	for _, required := range []string{"компилятор", "`-Wall`", "линтер", "статическ", "AddressSanitizer", "утеч", "`new`", "`delete`", "деление на ноль"} {
		if !strings.Contains(quizText, required) {
			t.Fatalf("W02 quiz must cover C++ checks and memory basics; missing %q", required)
		}
	}
	task, ok := manifest.TaskByID("W02-T01")
	if !ok {
		t.Fatalf("W02-T01 not found")
	}
	if len(task.Checks) == 0 {
		t.Fatalf("W02-T01 must have automated checks")
	}
	checkCommand := task.Checks[0].Command
	if !strings.Contains(checkCommand, "scripts/checks/cpp/w02-calculator.sh") {
		t.Fatalf("W02-T01 must run the C++ calculator checker, got %q", checkCommand)
	}
	if strings.Contains(checkCommand, "markdown-evidence") {
		t.Fatalf("W02-T01 should verify practice, not README evidence: %q", checkCommand)
	}
	checkData, err := os.ReadFile(filepath.Join(root, "scripts", "checks", "cpp", "w02-calculator.sh"))
	if err != nil {
		t.Fatalf("read W02 calculator checker: %v", err)
	}
	for _, required := range []string{"-std=c++17", "-Wall", "-Wextra", "-Wpedantic", "-Werror", "-fsanitize=address,undefined", "division by zero", "calculator check passed"} {
		if !strings.Contains(string(checkData), required) {
			t.Fatalf("W02 calculator checker missing %q", required)
		}
	}
}

func parsePlanWeeks(plan string) map[int]string {
	weeks := make(map[int]string)
	re := regexp.MustCompile(`(?m)^### Неделя ([0-9]+)\. (.+)$`)
	for _, match := range re.FindAllStringSubmatch(plan, -1) {
		week := parseSmallInt(match[1])
		weeks[week] = strings.TrimSpace(match[2])
	}
	return weeks
}

func parseSmallInt(value string) int {
	result := 0
	for _, char := range value {
		result = result*10 + int(char-'0')
	}
	return result
}

func quizSearchText(quiz Quiz) string {
	var builder strings.Builder
	builder.WriteString(quiz.Title)
	for _, question := range quiz.Questions {
		builder.WriteString("\n")
		builder.WriteString(question.Prompt)
		builder.WriteString("\n")
		builder.WriteString(question.Explanation)
		for _, option := range question.Options {
			builder.WriteString("\n")
			builder.WriteString(option.Text)
		}
	}
	return builder.String()
}

func TestLoadCourseManifestWithLessonsAndQuizzes(t *testing.T) {
	root := newLessonQuizRoot(t)

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	module := manifest.Modules[0]
	if got := len(module.Lessons); got != 1 {
		t.Fatalf("lessons len = %d, want 1", got)
	}
	lesson := module.Lessons[0]
	if lesson.ID != "W01-L01" || lesson.Title != "Терминал и файлы" || lesson.EstimatedMinutes != 35 {
		t.Fatalf("lesson = %#v", lesson)
	}
	content, err := LoadLessonContent(root, lesson)
	if err != nil {
		t.Fatalf("LoadLessonContent returned error: %v", err)
	}
	if !strings.Contains(content, "Основной материал W01") {
		t.Fatalf("lesson content = %q", content)
	}

	if got := len(module.Quizzes); got != 1 {
		t.Fatalf("quizzes len = %d, want 1", got)
	}
	quizRef := module.Quizzes[0]
	if quizRef.ID != "W01-Q01" || quizRef.PassingScore != 2 {
		t.Fatalf("quizRef = %#v", quizRef)
	}
}

func TestLoadCourseManifestWithModuleFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "course", "modules"), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	writeFile(t, filepath.Join(root, "course", "course.yml"), `course_id: cs-foundation-20w
version: 1
student:
  name: ""
  github: ""
settings:
  weekly_hours: 20
  default_branch: main
  progress_branch_prefix: task/
module_files:
  - modules/W00-setup.yml
`)
	writeFile(t, filepath.Join(root, "course", "modules", "W00-setup.yml"), `id: W00
title: "Подготовка среды"
week: 0
status: available
estimated_hours: 4
goals:
  - "Проверить рабочее окружение"
prerequisites: []
resources: []
tasks:
  - id: W00-T01
    title: "Automated environment check"
    type: setup
    difficulty: core
    workspace: "workspace/setup/w00-environment"
    instructions: "Run the automated environment check"
    evidence: []
    checks:
      - id: environment-check
        kind: command
        cwd: "."
        command: "bash scripts/checks/setup/w00-environment.sh"
        timeout_seconds: 10
    rubric:
      theory: 1
      practice: 2
      engineering: 1
`)

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(manifest.Modules) != 1 {
		t.Fatalf("modules len = %d, want 1", len(manifest.Modules))
	}
	task, ok := manifest.TaskByID("W00-T01")
	if !ok {
		t.Fatalf("TaskByID did not find W00-T01")
	}
	if task.ModuleID != "W00" {
		t.Fatalf("ModuleID = %q, want W00", task.ModuleID)
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) returned error: %v", path, err)
	}
}
