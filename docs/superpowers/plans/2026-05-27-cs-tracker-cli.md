# CS Tracker CLI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Реализовать CLI `csctl` для локального трекера курса: manifest/state, старт модулей и задач, автопроверки command-kind, Obsidian Markdown, weekly reports и базовая Git/GitHub-автоматизация.

**Architecture:** CLI строится как Go-приложение с Cobra-командами и тонким слоем `internal/cli`; вся логика живет в пакетах `course`, `progress`, `vault`, `checks`, `report`, `gitops`, `mentor`. Source of truth остается в файлах репозитория: `course/*.yml`, `progress/*.yml`, `progress/check-runs/*.json`, `vault/**/*.md`; SQLite и web UI не входят в CLI MVP.

**Tech Stack:** Go 1.22+, Cobra, `gopkg.in/yaml.v3`, стандартные `encoding/json`, `os/exec`, `context`, `text/template`, Git subprocess, optional `gh`.

---

## Scope

В плане реализуются команды из CLI-раздела спецификации:

- `csctl init`
- `csctl status`
- `csctl module list`
- `csctl module start W01`
- `csctl task start W01-T01`
- `csctl check W01-T01`
- `csctl check module W01`
- `csctl note new concept "Process" --topic os`
- `csctl report week W01`
- `csctl git branch-task W01-T01`
- `csctl git commit-progress --message "W01 progress"`
- `csctl git submit W01-T01`
- `csctl mentor apply-review W01 --status accepted --score 13`

В этот план не входят: local web dashboard, GitHub Actions workflow file, специализированные runners `cpp/go/python/sql/frontend`, полнотекстовый поиск заметок, SQLite cache.

## File Structure

- Create: `app/go.mod` - Go module and CLI dependencies.
- Create: `app/Makefile` - build, test, format, setup commands.
- Create: `app/cmd/csctl/main.go` - binary entry point.
- Create: `app/internal/app/app.go` - shared runtime config: root path, IO, clock.
- Create: `app/internal/cli/root.go` - Cobra root command, global flags, version.
- Create: `app/internal/cli/init.go` - `init` command.
- Create: `app/internal/cli/status.go` - `status` command.
- Create: `app/internal/cli/module.go` - `module list` and `module start`.
- Create: `app/internal/cli/task.go` - `task start`.
- Create: `app/internal/cli/check.go` - `check <task>` and `check module <module>`.
- Create: `app/internal/cli/note.go` - `note new concept`.
- Create: `app/internal/cli/report.go` - `report week`.
- Create: `app/internal/cli/git.go` - `git branch-task`, `git commit-progress`, `git submit`.
- Create: `app/internal/cli/mentor.go` - `mentor apply-review`.
- Create: `app/internal/course/model.go` - course manifest structs.
- Create: `app/internal/course/loader.go` - manifest loading and lookup.
- Create: `app/internal/progress/model.go` - progress state structs and statuses.
- Create: `app/internal/progress/store.go` - atomic load/save/init of `progress/state.yml`.
- Create: `app/internal/vault/generator.go` - module/task/concept/dashboard Markdown generation.
- Create: `app/internal/checks/model.go` - check run result structs.
- Create: `app/internal/checks/runner.go` - task/module check orchestration.
- Create: `app/internal/checks/command.go` - command-kind execution with logs and timeout.
- Create: `app/internal/report/week.go` - weekly Markdown report generation.
- Create: `app/internal/gitops/client.go` - Git and `gh` subprocess wrapper.
- Create: `app/internal/mentor/review.go` - mentor review persistence and state updates.
- Create: `app/internal/testkit/repo.go` - temp course repo helper for tests.
- Create: `app/README.md` - CLI build/run instructions.

---

### Task 1: Go Module And CLI Skeleton

**Files:**
- Create: `app/go.mod`
- Create: `app/Makefile`
- Create: `app/cmd/csctl/main.go`
- Create: `app/internal/app/app.go`
- Create: `app/internal/cli/root.go`
- Create: `app/internal/testkit/repo.go`
- Test: `app/internal/cli/root_test.go`

- [ ] **Step 1: Write the failing root command test**

Add `app/internal/cli/root_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
)

func TestRootVersion(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cfg := app.Config{
		Root:   t.TempDir(),
		Stdout: &stdout,
		Stderr: &stderr,
		Now:    func() time.Time { return time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC) },
	}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"--version"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext returned error: %v", err)
	}

	if got := stdout.String(); !strings.Contains(got, "csctl dev") {
		t.Fatalf("stdout = %q, want version output", got)
	}
	if got := stderr.String(); got != "" {
		t.Fatalf("stderr = %q, want empty stderr", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd app
go test ./internal/cli -run TestRootVersion -v
```

Expected: FAIL because `app/go.mod`, `app/internal/app`, and `NewRoot` do not exist.

- [ ] **Step 3: Add module, app config, root command, binary entry point**

Create `app/go.mod`:

```go
module cs-progress-tracker/app

go 1.22

require github.com/spf13/cobra v1.8.1
```

Create `app/internal/app/app.go`:

```go
package app

import (
	"io"
	"os"
	"time"
)

type Config struct {
	Root    string
	Stdout  io.Writer
	Stderr  io.Writer
	Stdin   io.Reader
	Now     func() time.Time
	Version string
}

func DefaultConfig() Config {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	return Config{
		Root:    wd,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Stdin:   os.Stdin,
		Now:     time.Now,
		Version: "dev",
	}
}
```

Create `app/internal/cli/root.go`:

```go
package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"github.com/spf13/cobra"
)

func NewRoot(cfg app.Config) *cobra.Command {
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	cmd := &cobra.Command{
		Use:           "csctl",
		Short:         "Local CS course progress tracker",
		Version:       cfg.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.SetOut(cfg.Stdout)
	cmd.SetErr(cfg.Stderr)
	cmd.PersistentFlags().StringVar(&cfg.Root, "root", cfg.Root, "course repository root")
	cmd.SetVersionTemplate(fmt.Sprintf("csctl %s\n", cfg.Version))
	return cmd
}
```

Create `app/cmd/csctl/main.go`:

```go
package main

import (
	"context"
	"fmt"
	"os"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/cli"
)

func main() {
	cmd := cli.NewRoot(app.DefaultConfig())
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Create `app/Makefile`:

```makefile
.PHONY: build test fmt setup

build:
	go build -o bin/csctl ./cmd/csctl

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

setup:
	go mod download
```

- [ ] **Step 4: Add reusable temp repo test helper**

Create `app/internal/testkit/repo.go`:

```go
package testkit

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func NewCourseRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "course"))
	mkdir(t, filepath.Join(root, "workspace", "linux", "w01-dir-analyzer"))
	write(t, filepath.Join(root, "course", "course.yml"), sampleCourseYAML())
	cmd := exec.Command("git", "init")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v\n%s", err, out)
	}
	return root
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) failed: %v", path, err)
	}
}

func write(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) failed: %v", path, err)
	}
}

func sampleCourseYAML() string {
	return `course_id: cs-foundation-20w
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
    status: locked
    estimated_hours: 20
    goals:
      - "Use terminal confidently"
    prerequisites: []
    resources:
      - title: "Yandex Linux Handbook"
        type: handbook
        lang: ru
        url: "https://education.yandex.ru/handbook/linux"
    tasks:
      - id: W01-T01
        title: "Directory analyzer bash script"
        type: code
        difficulty: core
        workspace: "workspace/linux/w01-dir-analyzer"
        instructions: "Write a bash script that analyzes files in a directory"
        evidence:
          - path: "workspace/linux/w01-dir-analyzer/analyze.sh"
          - path: "vault/02_Tasks/W01-T01.md"
        checks:
          - id: smoke
            kind: command
            cwd: "workspace/linux/w01-dir-analyzer"
            command: "bash -lc 'echo checked'"
            timeout_seconds: 5
        rubric:
          theory: 2
          practice: 3
          engineering: 2
`
}
```

- [ ] **Step 5: Run tests to verify root passes**

Run:

```bash
cd app
go mod tidy
go test ./internal/cli -run TestRootVersion -v
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add app/go.mod app/go.sum app/Makefile app/cmd/csctl/main.go app/internal/app/app.go app/internal/cli/root.go app/internal/cli/root_test.go app/internal/testkit/repo.go
git commit -m "feat: scaffold csctl cli"
```

---

### Task 2: Course Manifest Loader

**Files:**
- Create: `app/internal/course/model.go`
- Create: `app/internal/course/loader.go`
- Test: `app/internal/course/loader_test.go`

- [ ] **Step 1: Write the failing manifest loader test**

Add `app/internal/course/loader_test.go`:

```go
package course

import (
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
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd app
go test ./internal/course -run TestLoadCourseManifest -v
```

Expected: FAIL because package `course` is not implemented.

- [ ] **Step 3: Implement manifest models**

Create `app/internal/course/model.go`:

```go
package course

type Manifest struct {
	CourseID string     `yaml:"course_id"`
	Version  int        `yaml:"version"`
	Student  Student    `yaml:"student"`
	Settings Settings   `yaml:"settings"`
	Modules  []Module   `yaml:"modules"`
	taskByID map[string]Task
}

type Student struct {
	Name   string `yaml:"name"`
	GitHub string `yaml:"github"`
}

type Settings struct {
	WeeklyHours          int    `yaml:"weekly_hours"`
	DefaultBranch        string `yaml:"default_branch"`
	ProgressBranchPrefix string `yaml:"progress_branch_prefix"`
}

type Module struct {
	ID             string     `yaml:"id"`
	Title          string     `yaml:"title"`
	Week           int        `yaml:"week"`
	Status         string     `yaml:"status"`
	EstimatedHours int        `yaml:"estimated_hours"`
	Goals          []string   `yaml:"goals"`
	Prerequisites  []string   `yaml:"prerequisites"`
	Resources      []Resource `yaml:"resources"`
	Tasks          []Task     `yaml:"tasks"`
}

type Resource struct {
	Title string `yaml:"title"`
	Type  string `yaml:"type"`
	Lang  string `yaml:"lang"`
	URL   string `yaml:"url"`
}

type Task struct {
	ID           string            `yaml:"id"`
	Title        string            `yaml:"title"`
	Type         string            `yaml:"type"`
	Difficulty   string            `yaml:"difficulty"`
	Workspace    string            `yaml:"workspace"`
	Instructions string            `yaml:"instructions"`
	Evidence     []Evidence        `yaml:"evidence"`
	Checks       []Check           `yaml:"checks"`
	Rubric       map[string]int    `yaml:"rubric"`
	ModuleID     string            `yaml:"-"`
	ModuleTitle  string            `yaml:"-"`
	ModuleWeek   int               `yaml:"-"`
	Extra        map[string]string `yaml:"-"`
}

type Evidence struct {
	Path string `yaml:"path"`
}

type Check struct {
	ID             string `yaml:"id"`
	Kind           string `yaml:"kind"`
	CWD            string `yaml:"cwd"`
	Command        string `yaml:"command"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

func (m *Manifest) TaskByID(id string) (Task, bool) {
	if m.taskByID == nil {
		return Task{}, false
	}
	task, ok := m.taskByID[id]
	return task, ok
}

func (m *Manifest) ModuleByID(id string) (Module, bool) {
	for _, module := range m.Modules {
		if module.ID == id {
			return module, true
		}
	}
	return Module{}, false
}
```

- [ ] **Step 4: Implement loader and validation**

Create `app/internal/course/loader.go`:

```go
package course

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func Load(root string) (*Manifest, error) {
	path := filepath.Join(root, "course", "course.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read course manifest: %w", err)
	}
	var manifest Manifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse course manifest: %w", err)
	}
	if manifest.CourseID == "" {
		return nil, fmt.Errorf("course manifest has empty course_id")
	}
	if len(manifest.Modules) == 0 {
		return nil, fmt.Errorf("course manifest has no modules")
	}
	manifest.taskByID = map[string]Task{}
	for moduleIndex := range manifest.Modules {
		module := &manifest.Modules[moduleIndex]
		if module.ID == "" {
			return nil, fmt.Errorf("module at index %d has empty id", moduleIndex)
		}
		for taskIndex := range module.Tasks {
			task := module.Tasks[taskIndex]
			if task.ID == "" {
				return nil, fmt.Errorf("task at module %s index %d has empty id", module.ID, taskIndex)
			}
			task.ModuleID = module.ID
			task.ModuleTitle = module.Title
			task.ModuleWeek = module.Week
			if _, exists := manifest.taskByID[task.ID]; exists {
				return nil, fmt.Errorf("duplicate task id %s", task.ID)
			}
			manifest.taskByID[task.ID] = task
			module.Tasks[taskIndex] = task
		}
	}
	return &manifest, nil
}
```

- [ ] **Step 5: Run tests**

Run:

```bash
cd app
go test ./internal/course -v
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add app/go.mod app/go.sum app/internal/course/model.go app/internal/course/loader.go app/internal/course/loader_test.go
git commit -m "feat: load course manifest"
```

---

### Task 3: Progress State Store

**Files:**
- Create: `app/internal/progress/model.go`
- Create: `app/internal/progress/store.go`
- Test: `app/internal/progress/store_test.go`

- [ ] **Step 1: Write the failing state initialization test**

Add `app/internal/progress/store_test.go`:

```go
package progress

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/testkit"
)

func TestLoadOrInitCreatesStateFromManifest(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)

	state, created, err := LoadOrInit(root, manifest, now)
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	if !created {
		t.Fatalf("created = false, want true")
	}
	if state.CourseID != "cs-foundation-20w" {
		t.Fatalf("CourseID = %q", state.CourseID)
	}
	if state.CurrentModule != "W01" {
		t.Fatalf("CurrentModule = %q", state.CurrentModule)
	}
	if state.Modules["W01"].Status != ModuleAvailable {
		t.Fatalf("W01 status = %q", state.Modules["W01"].Status)
	}
	if state.Modules["W01"].Tasks["W01-T01"].Status != TaskTodo {
		t.Fatalf("W01-T01 status = %q", state.Modules["W01"].Tasks["W01-T01"].Status)
	}
	if _, err := os.Stat(filepath.Join(root, "progress", "state.yml")); err != nil {
		t.Fatalf("state.yml was not written: %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd app
go test ./internal/progress -run TestLoadOrInitCreatesStateFromManifest -v
```

Expected: FAIL because package `progress` is not implemented.

- [ ] **Step 3: Implement progress models**

Create `app/internal/progress/model.go`:

```go
package progress

const (
	ModuleLocked       = "locked"
	ModuleAvailable    = "available"
	ModuleActive       = "active"
	ModuleSubmitted    = "submitted"
	ModuleNeedsChanges = "needs_changes"
	ModuleAccepted     = "accepted"
	ModuleFailed       = "failed"
	ModuleRedo         = "redo"

	TaskTodo         = "todo"
	TaskInProgress   = "in_progress"
	TaskBlocked      = "blocked"
	TaskCheckFailed  = "check_failed"
	TaskCheckPassed  = "check_passed"
	TaskSubmitted    = "submitted"
	TaskMentorReview = "mentor_review"
	TaskAccepted     = "accepted"
	TaskRedo         = "redo"
)

type State struct {
	CourseID      string                 `yaml:"course_id"`
	Student       Student                `yaml:"student"`
	CurrentModule string                 `yaml:"current_module"`
	Modules       map[string]ModuleState `yaml:"modules"`
}

type Student struct {
	Name   string `yaml:"name"`
	GitHub string `yaml:"github"`
}

type ModuleState struct {
	Status      string               `yaml:"status"`
	StartedAt   *string              `yaml:"started_at"`
	CompletedAt *string              `yaml:"completed_at"`
	Score       *int                 `yaml:"score"`
	Tasks       map[string]TaskState `yaml:"tasks"`
}

type TaskState struct {
	Status       string  `yaml:"status"`
	Attempts     int     `yaml:"attempts"`
	LastCheckRun string  `yaml:"last_check_run"`
	MentorStatus string  `yaml:"mentor_status"`
	PRURL        *string `yaml:"pr_url"`
}
```

- [ ] **Step 4: Implement atomic state store**

Create `app/internal/progress/store.go`:

```go
package progress

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"cs-progress-tracker/app/internal/course"
	"gopkg.in/yaml.v3"
)

func Load(root string) (*State, error) {
	data, err := os.ReadFile(statePath(root))
	if err != nil {
		return nil, fmt.Errorf("read progress state: %w", err)
	}
	var state State
	if err := yaml.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("parse progress state: %w", err)
	}
	if state.Modules == nil {
		state.Modules = map[string]ModuleState{}
	}
	return &state, nil
}

func LoadOrInit(root string, manifest *course.Manifest, now time.Time) (*State, bool, error) {
	if state, err := Load(root); err == nil {
		return state, false, nil
	} else if !os.IsNotExist(err) {
		return nil, false, err
	}
	state := NewState(manifest)
	if err := Save(root, state); err != nil {
		return nil, false, err
	}
	return state, true, nil
}

func NewState(manifest *course.Manifest) *State {
	state := &State{
		CourseID: manifest.CourseID,
		Student: Student{
			Name:   manifest.Student.Name,
			GitHub: manifest.Student.GitHub,
		},
		Modules: map[string]ModuleState{},
	}
	for index, module := range manifest.Modules {
		status := ModuleLocked
		if index == 0 || len(module.Prerequisites) == 0 {
			status = ModuleAvailable
		}
		if state.CurrentModule == "" {
			state.CurrentModule = module.ID
		}
		tasks := map[string]TaskState{}
		for _, task := range module.Tasks {
			tasks[task.ID] = TaskState{Status: TaskTodo, MentorStatus: "pending"}
		}
		state.Modules[module.ID] = ModuleState{Status: status, Tasks: tasks}
	}
	return state
}

func Save(root string, state *State) error {
	if err := os.MkdirAll(filepath.Join(root, "progress"), 0o755); err != nil {
		return fmt.Errorf("create progress directory: %w", err)
	}
	data, err := yaml.Marshal(state)
	if err != nil {
		return fmt.Errorf("marshal progress state: %w", err)
	}
	path := statePath(root)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write temporary progress state: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace progress state: %w", err)
	}
	return nil
}

func statePath(root string) string {
	return filepath.Join(root, "progress", "state.yml")
}
```

- [ ] **Step 5: Run tests**

Run:

```bash
cd app
go test ./internal/progress -v
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add app/internal/progress/model.go app/internal/progress/store.go app/internal/progress/store_test.go
git commit -m "feat: persist progress state"
```

---

### Task 4: `csctl init`

**Files:**
- Modify: `app/internal/cli/root.go`
- Create: `app/internal/cli/init.go`
- Create: `app/internal/vault/generator.go`
- Test: `app/internal/cli/init_test.go`
- Test: `app/internal/vault/generator_test.go`

- [ ] **Step 1: Write the failing vault generator test**

Add `app/internal/vault/generator_test.go`:

```go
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
```

- [ ] **Step 2: Write the failing init command test**

Add `app/internal/cli/init_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/testkit"
)

func TestInitCreatesProgressAndVault(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cfg := app.Config{
		Root:   root,
		Stdout: &stdout,
		Stderr: &stderr,
		Now:    func() time.Time { return time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC) },
	}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"init"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("init returned error: %v\nstderr=%s", err, stderr.String())
	}

	for _, path := range []string{
		"progress/state.yml",
		"vault/00_Dashboard/Course Dashboard.md",
		"vault/01_Modules",
		"vault/02_Tasks",
		"vault/09_Reviews",
	} {
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
			t.Fatalf("%s was not created: %v", path, err)
		}
	}
	if got := stdout.String(); !strings.Contains(got, "Initialized cs-progress-tracker") {
		t.Fatalf("stdout = %q", got)
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run:

```bash
cd app
go test ./internal/vault ./internal/cli -run 'TestCreateDashboardWritesObsidianMarkdown|TestInitCreatesProgressAndVault' -v
```

Expected: FAIL because `vault` and `init` are not implemented.

- [ ] **Step 4: Implement base vault generation**

Create `app/internal/vault/generator.go` with:

```go
package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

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
	return os.WriteFile(path, []byte(content), 0o644)
}

func moduleLinks(manifest *course.Manifest) string {
	var lines []string
	for _, module := range manifest.Modules {
		lines = append(lines, fmt.Sprintf("- [[%s]] %s", module.ID, module.Title))
	}
	return strings.Join(lines, "\n")
}
```

- [ ] **Step 5: Implement init command**

Add command registration in `app/internal/cli/root.go` after persistent flags:

```go
cmd.AddCommand(newInitCommand(cfg))
```

Create `app/internal/cli/init.go`:

```go
package cli

import (
	"fmt"
	"os/exec"
	"path/filepath"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/vault"
	"github.com/spf13/cobra"
)

func newInitCommand(cfg app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize local course progress state",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := filepath.Abs(cfg.Root)
			if err != nil {
				return err
			}
			if _, err := exec.LookPath("git"); err != nil {
				return fmt.Errorf("git is required: %w", err)
			}
			if out, err := gitOutput(root, "rev-parse", "--is-inside-work-tree"); err != nil || string(out) != "true\n" {
				return fmt.Errorf("%s is not a git repository", root)
			}
			manifest, err := course.Load(root)
			if err != nil {
				return err
			}
			state, _, err := progress.LoadOrInit(root, manifest, cfg.Now())
			if err != nil {
				return err
			}
			if err := vault.CreateBaseVault(root, manifest, state); err != nil {
				return err
			}
			printDependencyWarnings(cmd, []string{"g++", "go", "python3", "docker", "node", "npm", "gh"})
			fmt.Fprintln(cmd.OutOrStdout(), "Initialized cs-progress-tracker")
			return nil
		},
	}
}

func gitOutput(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	return cmd.Output()
}

func printDependencyWarnings(cmd *cobra.Command, names []string) {
	for _, name := range names {
		if _, err := exec.LookPath(name); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: dependency %s not found\n", name)
		}
	}
	if _, err := exec.LookPath("docker"); err == nil {
		check := exec.Command("docker", "compose", "version")
		if err := check.Run(); err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "warning: dependency docker compose not available")
		}
	}
}
```

- [ ] **Step 6: Run tests**

Run:

```bash
cd app
go test ./internal/vault ./internal/cli -run 'TestCreateDashboardWritesObsidianMarkdown|TestInitCreatesProgressAndVault' -v
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add app/internal/cli/root.go app/internal/cli/init.go app/internal/cli/init_test.go app/internal/vault/generator.go app/internal/vault/generator_test.go
git commit -m "feat: initialize course progress repository"
```

---

### Task 5: `status` And `module list`

**Files:**
- Modify: `app/internal/cli/root.go`
- Create: `app/internal/cli/status.go`
- Create: `app/internal/cli/module.go`
- Create: `app/internal/cli/git_helpers.go`
- Test: `app/internal/cli/status_test.go`
- Test: `app/internal/cli/module_test.go`

- [ ] **Step 1: Write failing tests**

Add `app/internal/cli/status_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestStatusShowsCurrentModuleAndTasks(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"status"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("status returned error: %v", err)
	}

	out := stdout.String()
	for _, want := range []string{"Current module: W01", "W01-T01", "todo"} {
		if !strings.Contains(out, want) {
			t.Fatalf("status output = %q, want %q", out, want)
		}
	}
}
```

Add `app/internal/cli/module_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestModuleListShowsManifestModulesWithState(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"module", "list"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("module list returned error: %v", err)
	}

	out := stdout.String()
	for _, want := range []string{"W01", "Linux, terminal, Git", "available"} {
		if !strings.Contains(out, want) {
			t.Fatalf("module list output = %q, want %q", out, want)
		}
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run:

```bash
cd app
go test ./internal/cli -run 'TestStatusShowsCurrentModuleAndTasks|TestModuleListShowsManifestModulesWithState' -v
```

Expected: FAIL because commands are not registered.

- [ ] **Step 3: Implement status command**

Create `app/internal/cli/status.go`:

```go
package cli

import (
	"fmt"
	"os/exec"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newStatusCommand(cfg app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show course progress status",
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Current module: %s\n", state.CurrentModule)
			for _, module := range manifest.Modules {
				moduleState := state.Modules[module.ID]
				fmt.Fprintf(cmd.OutOrStdout(), "\n%s %s [%s]\n", module.ID, module.Title, moduleState.Status)
				for _, task := range module.Tasks {
					taskState := moduleState.Tasks[task.ID]
					fmt.Fprintf(cmd.OutOrStdout(), "- %s %s [%s] attempts=%d last_check=%s\n", task.ID, task.Title, taskState.Status, taskState.Attempts, taskState.LastCheckRun)
				}
			}
			if out, err := gitCombined(cfg.Root, "status", "--short"); err == nil && string(out) != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "\nUncommitted files:\n%s", out)
			}
			if _, err := exec.LookPath("gh"); err == nil {
				if out, err := ghCombined(cfg.Root, "pr", "list", "--state", "open", "--limit", "5"); err == nil && string(out) != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "\nOpen pull requests:\n%s", out)
				}
			}
			return nil
		},
	}
}
```

- [ ] **Step 4: Implement module list command**

Create `app/internal/cli/module.go`:

```go
package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newModuleCommand(cfg app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "module", Short: "Work with course modules"}
	cmd.AddCommand(newModuleListCommand(cfg))
	return cmd
}

func newModuleListCommand(cfg app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List modules and statuses",
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			for _, module := range manifest.Modules {
				status := progress.ModuleLocked
				if moduleState, ok := state.Modules[module.ID]; ok {
					status = moduleState.Status
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s\tweek=%d\t%s\t%s\n", module.ID, module.Week, status, module.Title)
			}
			return nil
		},
	}
}
```

Create `app/internal/cli/git_helpers.go`:

```go
package cli

import "os/exec"

func gitCombined(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	return cmd.CombinedOutput()
}

func ghCombined(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("gh", args...)
	cmd.Dir = root
	return cmd.CombinedOutput()
}
```

Register commands in `app/internal/cli/root.go`:

```go
cmd.AddCommand(newStatusCommand(cfg))
cmd.AddCommand(newModuleCommand(cfg))
```

- [ ] **Step 5: Run tests**

Run:

```bash
cd app
go test ./internal/cli -run 'TestStatusShowsCurrentModuleAndTasks|TestModuleListShowsManifestModulesWithState' -v
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add app/internal/cli/root.go app/internal/cli/status.go app/internal/cli/module.go app/internal/cli/git_helpers.go app/internal/cli/status_test.go app/internal/cli/module_test.go
git commit -m "feat: show course status and modules"
```

---

### Task 6: `module start`

**Files:**
- Modify: `app/internal/cli/module.go`
- Modify: `app/internal/vault/generator.go`
- Test: `app/internal/cli/module_start_test.go`

- [ ] **Step 1: Write the failing module start test**

Add `app/internal/cli/module_start_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestModuleStartActivatesModuleAndCreatesNotes(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: func() time.Time {
		return time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	}}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"module", "start", "W01"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("module start returned error: %v", err)
	}

	state, err := progress.Load(root)
	if err != nil {
		t.Fatalf("progress.Load returned error: %v", err)
	}
	if state.Modules["W01"].Status != progress.ModuleActive {
		t.Fatalf("W01 status = %q", state.Modules["W01"].Status)
	}
	data, err := os.ReadFile(filepath.Join(root, "vault", "01_Modules", "W01.md"))
	if err != nil {
		t.Fatalf("module note was not created: %v", err)
	}
	if !strings.Contains(string(data), "type: module") || !strings.Contains(string(data), "[[W01-T01 Directory analyzer bash script]]") {
		t.Fatalf("module note content = %q", string(data))
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd app
go test ./internal/cli -run TestModuleStartActivatesModuleAndCreatesNotes -v
```

Expected: FAIL because `module start` is not implemented.

- [ ] **Step 3: Add module note generation**

Append to `app/internal/vault/generator.go`:

```go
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
```

- [ ] **Step 4: Implement `module start`**

Add subcommand registration in `newModuleCommand`:

```go
cmd.AddCommand(newModuleStartCommand(cfg))
```

Add to `app/internal/cli/module.go`:

```go
func newModuleStartCommand(cfg app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "start MODULE_ID",
		Short: "Start a course module",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			moduleID := args[0]
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			module, ok := manifest.ModuleByID(moduleID)
			if !ok {
				return fmt.Errorf("module %s not found", moduleID)
			}
			for _, prereq := range module.Prerequisites {
				prereqState := state.Modules[prereq]
				if prereqState.Status != progress.ModuleAccepted {
					return fmt.Errorf("module %s prerequisite %s is not accepted", moduleID, prereq)
				}
			}
			started := cfg.Now().UTC().Format(time.RFC3339)
			moduleState := state.Modules[moduleID]
			moduleState.Status = progress.ModuleActive
			moduleState.StartedAt = &started
			state.Modules[moduleID] = moduleState
			state.CurrentModule = moduleID
			if err := vault.CreateModuleNote(cfg.Root, module, moduleState); err != nil {
				return err
			}
			if err := progress.Save(cfg.Root, state); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Started module %s\n", moduleID)
			fmt.Fprintf(cmd.OutOrStdout(), "Create branch with: csctl git branch-task %s\n", moduleID)
			return nil
		},
	}
}
```

Add imports to `module.go`:

```go
import (
	"fmt"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/vault"
	"github.com/spf13/cobra"
)
```

- [ ] **Step 5: Run tests**

Run:

```bash
cd app
go test ./internal/cli -run 'TestModuleListShowsManifestModulesWithState|TestModuleStartActivatesModuleAndCreatesNotes' -v
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add app/internal/cli/module.go app/internal/cli/module_start_test.go app/internal/vault/generator.go
git commit -m "feat: start course modules"
```

---

### Task 7: `task start`

**Files:**
- Modify: `app/internal/cli/root.go`
- Create: `app/internal/cli/task.go`
- Modify: `app/internal/vault/generator.go`
- Test: `app/internal/cli/task_start_test.go`

- [ ] **Step 1: Write the failing task start test**

Add `app/internal/cli/task_start_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestTaskStartCreatesWorkspaceNoteAndUpdatesState(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	moduleState := state.Modules["W01"]
	moduleState.Status = progress.ModuleActive
	state.Modules["W01"] = moduleState
	if err := progress.Save(root, state); err != nil {
		t.Fatalf("progress.Save returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"task", "start", "W01-T01"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("task start returned error: %v", err)
	}

	state, err = progress.Load(root)
	if err != nil {
		t.Fatalf("progress.Load returned error: %v", err)
	}
	if state.Modules["W01"].Tasks["W01-T01"].Status != progress.TaskInProgress {
		t.Fatalf("task status = %q", state.Modules["W01"].Tasks["W01-T01"].Status)
	}
	if _, err := os.Stat(filepath.Join(root, "workspace", "linux", "w01-dir-analyzer")); err != nil {
		t.Fatalf("workspace was not created: %v", err)
	}
	note, err := os.ReadFile(filepath.Join(root, "vault", "02_Tasks", "W01-T01 Directory analyzer bash script.md"))
	if err != nil {
		t.Fatalf("task note was not created: %v", err)
	}
	if !strings.Contains(string(note), "Write a bash script") {
		t.Fatalf("task note = %q", string(note))
	}
	if !strings.Contains(stdout.String(), "workspace/linux/w01-dir-analyzer") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd app
go test ./internal/cli -run TestTaskStartCreatesWorkspaceNoteAndUpdatesState -v
```

Expected: FAIL because `task start` is not registered.

- [ ] **Step 3: Add task note generation**

Append to `app/internal/vault/generator.go`:

```go
func CreateTaskNote(root string, task course.Task) error {
	var evidence []string
	for _, item := range task.Evidence {
		evidence = append(evidence, "- [ ] `"+item.Path+"`")
	}
	var checks []string
	for _, check := range task.Checks {
		checks = append(checks, fmt.Sprintf("- `%s` (%s): `%s`", check.ID, check.Kind, check.Command))
	}
	content := fmt.Sprintf(`---
type: task
task_id: %s
module_id: %s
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

`, task.ID, task.ModuleID, task.Difficulty, task.ID, task.Title, task.Instructions, task.Workspace, strings.Join(evidence, "\n"), strings.Join(checks, "\n"))
	path := filepath.Join(root, "vault", "02_Tasks", task.ID+" "+task.Title+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
```

- [ ] **Step 4: Implement task command**

Create `app/internal/cli/task.go`:

```go
package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/vault"
	"github.com/spf13/cobra"
)

func newTaskCommand(cfg app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "task", Short: "Work with course tasks"}
	cmd.AddCommand(newTaskStartCommand(cfg))
	return cmd
}

func newTaskStartCommand(cfg app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "start TASK_ID",
		Short: "Start a course task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskID := args[0]
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			task, ok := manifest.TaskByID(taskID)
			if !ok {
				return fmt.Errorf("task %s not found", taskID)
			}
			moduleState := state.Modules[task.ModuleID]
			if moduleState.Status != progress.ModuleActive {
				return fmt.Errorf("module %s is not active", task.ModuleID)
			}
			taskState := moduleState.Tasks[taskID]
			taskState.Status = progress.TaskInProgress
			moduleState.Tasks[taskID] = taskState
			state.Modules[task.ModuleID] = moduleState
			if err := os.MkdirAll(filepath.Join(cfg.Root, task.Workspace), 0o755); err != nil {
				return err
			}
			if err := vault.CreateTaskNote(cfg.Root, task); err != nil {
				return err
			}
			if err := progress.Save(cfg.Root, state); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Started task %s\nWorkspace: %s\nInstructions: %s\n", task.ID, task.Workspace, task.Instructions)
			return nil
		},
	}
}
```

Register in `app/internal/cli/root.go`:

```go
cmd.AddCommand(newTaskCommand(cfg))
```

- [ ] **Step 5: Run tests**

Run:

```bash
cd app
go test ./internal/cli -run TestTaskStartCreatesWorkspaceNoteAndUpdatesState -v
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add app/internal/cli/root.go app/internal/cli/task.go app/internal/cli/task_start_test.go app/internal/vault/generator.go
git commit -m "feat: start course tasks"
```

---

### Task 8: Command Checks And `check module`

**Files:**
- Modify: `app/internal/cli/root.go`
- Create: `app/internal/cli/check.go`
- Create: `app/internal/checks/model.go`
- Create: `app/internal/checks/command.go`
- Create: `app/internal/checks/runner.go`
- Test: `app/internal/checks/runner_test.go`
- Test: `app/internal/cli/check_test.go`

- [ ] **Step 1: Write failing runner tests**

Add `app/internal/checks/runner_test.go`:

```go
package checks

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestRunTaskCommandCheckWritesResultAndUpdatesState(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	now := time.Date(2026, 6, 3, 18, 22, 1, 0, time.UTC)

	result, err := RunTask(root, manifest, state, "W01-T01", Options{Now: func() time.Time { return now }, AssumeYes: true})
	if err != nil {
		t.Fatalf("RunTask returned error: %v", err)
	}
	if result.Status != StatusPassed {
		t.Fatalf("status = %q", result.Status)
	}
	if result.CheckRunID != "2026-06-03T18-22-01Z-W01-T01" {
		t.Fatalf("CheckRunID = %q", result.CheckRunID)
	}
	if _, err := os.Stat(filepath.Join(root, "progress", "check-runs", "2026-06-03T18-22-01Z-W01-T01.json")); err != nil {
		t.Fatalf("check result json was not written: %v", err)
	}
	if state.Modules["W01"].Tasks["W01-T01"].Status != progress.TaskCheckPassed {
		t.Fatalf("task status = %q", state.Modules["W01"].Tasks["W01-T01"].Status)
	}
	if state.Modules["W01"].Tasks["W01-T01"].Attempts != 1 {
		t.Fatalf("attempts = %d", state.Modules["W01"].Tasks["W01-T01"].Attempts)
	}
}
```

- [ ] **Step 2: Write failing CLI check test**

Add `app/internal/cli/check_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestCheckCommandRunsTaskChecks(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: func() time.Time {
		return time.Date(2026, 6, 3, 18, 22, 1, 0, time.UTC)
	}}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"check", "W01-T01", "--yes"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("check returned error: %v", err)
	}
	if got := stdout.String(); !strings.Contains(got, "W01-T01 passed") {
		t.Fatalf("stdout = %q", got)
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run:

```bash
cd app
go test ./internal/checks ./internal/cli -run 'TestRunTaskCommandCheckWritesResultAndUpdatesState|TestCheckCommandRunsTaskChecks' -v
```

Expected: FAIL because `checks` package and `check` command are not implemented.

- [ ] **Step 4: Implement check result models**

Create `app/internal/checks/model.go`:

```go
package checks

const (
	StatusPassed = "passed"
	StatusFailed = "failed"
)

type RunResult struct {
	CheckRunID string        `json:"check_run_id"`
	TaskID     string        `json:"task_id"`
	Status     string        `json:"status"`
	StartedAt  string        `json:"started_at"`
	FinishedAt string        `json:"finished_at"`
	DurationMS int64         `json:"duration_ms"`
	Checks     []CheckResult `json:"checks"`
}

type CheckResult struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	ExitCode   int    `json:"exit_code"`
	StdoutPath string `json:"stdout_path,omitempty"`
	StderrPath string `json:"stderr_path,omitempty"`
}
```

- [ ] **Step 5: Implement command check execution**

Create `app/internal/checks/command.go`:

```go
package checks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"cs-progress-tracker/app/internal/course"
)

func runCommandCheck(root string, runID string, check course.Check) CheckResult {
	timeout := time.Duration(check.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result := CheckResult{ID: check.ID, Status: StatusPassed}
	if check.Kind != "command" {
		result.Status = StatusFailed
		result.ExitCode = 127
		return result
	}
	if !allowedCommand(check.Command) {
		result.Status = StatusFailed
		result.ExitCode = 126
		return result
	}
	cmd := exec.CommandContext(ctx, "bash", "-lc", check.Command)
	cmd.Dir = filepath.Join(root, check.CWD)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result.ExitCode = exitCode(err)
	if err != nil || ctx.Err() != nil {
		result.Status = StatusFailed
	}
	if stdout.Len() > 0 || result.Status == StatusFailed {
		result.StdoutPath = writeLog(root, runID, check.ID, "stdout", stdout.String())
	}
	if stderr.Len() > 0 || result.Status == StatusFailed {
		result.StderrPath = writeLog(root, runID, check.ID, "stderr", stderr.String())
	}
	return result
}

func allowedCommand(command string) bool {
	trimmed := strings.TrimSpace(command)
	allowedPrefixes := []string{"bash ", "go test ", "go vet ", "python3 ", "pytest ", "npm ", "docker compose "}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return false
}

func writeLog(root string, runID string, checkID string, stream string, content string) string {
	rel := filepath.Join("progress", "check-runs", "logs", fmt.Sprintf("%s-%s-%s.txt", runID, checkID, stream))
	path := filepath.Join(root, rel)
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, []byte(content), 0o644)
	return rel
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return 1
}
```

- [ ] **Step 6: Implement task and module check orchestration**

Create `app/internal/checks/runner.go`:

```go
package checks

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

type Options struct {
	Now       func() time.Time
	AssumeYes bool
	CI        bool
	Output    io.Writer
}

func RunTask(root string, manifest *course.Manifest, state *progress.State, taskID string, opts Options) (*RunResult, error) {
	task, ok := manifest.TaskByID(taskID)
	if !ok {
		return nil, fmt.Errorf("task %s not found", taskID)
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	start := now().UTC()
	runID := strings.ReplaceAll(start.Format(time.RFC3339), ":", "-") + "-" + task.ID
	result := &RunResult{
		CheckRunID: runID,
		TaskID:     task.ID,
		Status:     StatusPassed,
		StartedAt:  start.Format(time.RFC3339),
	}
	for _, check := range task.Checks {
		if opts.Output != nil {
			fmt.Fprintf(opts.Output, "Running %s: %s\n", check.ID, check.Command)
		}
		checkResult := runCommandCheck(root, runID, check)
		result.Checks = append(result.Checks, checkResult)
		if checkResult.Status != StatusPassed {
			result.Status = StatusFailed
		}
	}
	finished := now().UTC()
	result.FinishedAt = finished.Format(time.RFC3339)
	result.DurationMS = finished.Sub(start).Milliseconds()
	if err := writeResult(root, result); err != nil {
		return nil, err
	}
	updateTaskState(state, task, result)
	if err := progress.Save(root, state); err != nil {
		return nil, err
	}
	return result, nil
}

func RunModule(root string, manifest *course.Manifest, state *progress.State, moduleID string, opts Options) ([]*RunResult, error) {
	module, ok := manifest.ModuleByID(moduleID)
	if !ok {
		return nil, fmt.Errorf("module %s not found", moduleID)
	}
	var results []*RunResult
	for _, task := range module.Tasks {
		if len(task.Checks) == 0 {
			continue
		}
		result, err := RunTask(root, manifest, state, task.ID, opts)
		if err != nil {
			return results, err
		}
		results = append(results, result)
	}
	return results, nil
}

func writeResult(root string, result *RunResult) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "progress", "check-runs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, result.CheckRunID+".json")
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func updateTaskState(state *progress.State, task course.Task, result *RunResult) {
	moduleState := state.Modules[task.ModuleID]
	taskState := moduleState.Tasks[task.ID]
	taskState.Attempts++
	taskState.LastCheckRun = result.CheckRunID
	if result.Status == StatusPassed {
		taskState.Status = progress.TaskCheckPassed
	} else {
		taskState.Status = progress.TaskCheckFailed
	}
	moduleState.Tasks[task.ID] = taskState
	state.Modules[task.ModuleID] = moduleState
}
```

- [ ] **Step 7: Implement CLI command**

Create `app/internal/cli/check.go`:

```go
package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/checks"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newCheckCommand(cfg app.Config) *cobra.Command {
	var yes bool
	var ci bool
	cmd := &cobra.Command{
		Use:   "check TASK_ID",
		Short: "Run task checks",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			result, err := checks.RunTask(cfg.Root, manifest, state, args[0], checks.Options{Now: cfg.Now, AssumeYes: yes, CI: ci, Output: cmd.OutOrStdout()})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", result.TaskID, result.Status)
			return nil
		},
	}
	cmd.PersistentFlags().BoolVar(&yes, "yes", false, "run manifest commands without interactive confirmation")
	cmd.PersistentFlags().BoolVar(&ci, "ci", false, "run in CI mode")
	cmd.AddCommand(newCheckModuleCommand(cfg, &yes, &ci))
	return cmd
}

func newCheckModuleCommand(cfg app.Config, yes *bool, ci *bool) *cobra.Command {
	return &cobra.Command{
		Use:   "module MODULE_ID",
		Short: "Run all checks in a module",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			results, err := checks.RunModule(cfg.Root, manifest, state, args[0], checks.Options{Now: cfg.Now, AssumeYes: *yes, CI: *ci, Output: cmd.OutOrStdout()})
			if err != nil {
				return err
			}
			for _, result := range results {
				fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", result.TaskID, result.Status)
			}
			return nil
		},
	}
}
```

Register in `app/internal/cli/root.go`:

```go
cmd.AddCommand(newCheckCommand(cfg))
```

- [ ] **Step 8: Run tests**

Run:

```bash
cd app
go test ./internal/checks ./internal/cli -run 'TestRunTaskCommandCheckWritesResultAndUpdatesState|TestCheckCommandRunsTaskChecks' -v
```

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add app/internal/cli/root.go app/internal/cli/check.go app/internal/cli/check_test.go app/internal/checks/model.go app/internal/checks/command.go app/internal/checks/runner.go app/internal/checks/runner_test.go
git commit -m "feat: run command checks"
```

---

### Task 9: Concept Notes And Weekly Reports

**Files:**
- Modify: `app/internal/cli/root.go`
- Create: `app/internal/cli/note.go`
- Create: `app/internal/cli/report.go`
- Create: `app/internal/report/week.go`
- Modify: `app/internal/vault/generator.go`
- Test: `app/internal/cli/note_test.go`
- Test: `app/internal/report/week_test.go`
- Test: `app/internal/cli/report_test.go`

- [ ] **Step 1: Write failing note command test**

Add `app/internal/cli/note_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/testkit"
)

func TestNoteNewConceptCreatesMarkdown(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"note", "new", "concept", "Process", "--topic", "os"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("note returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "vault", "04_Knowledge_Base", "Process.md"))
	if err != nil {
		t.Fatalf("concept note was not written: %v", err)
	}
	if text := string(data); !strings.Contains(text, "type: concept") || !strings.Contains(text, "topic: os") {
		t.Fatalf("concept note = %q", text)
	}
}
```

- [ ] **Step 2: Write failing weekly report test**

Add `app/internal/report/week_test.go`:

```go
package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestGenerateWeekReportWritesMarkdown(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}

	path, err := GenerateWeek(root, manifest, state, "W01")
	if err != nil {
		t.Fatalf("GenerateWeek returned error: %v", err)
	}
	if path != filepath.Join(root, "progress", "weekly-reports", "W01.md") {
		t.Fatalf("path = %q", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("report was not written: %v", err)
	}
	if text := string(data); !strings.Contains(text, "# Weekly report W01") || !strings.Contains(text, "W01-T01") {
		t.Fatalf("report = %q", text)
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run:

```bash
cd app
go test ./internal/cli ./internal/report -run 'TestNoteNewConceptCreatesMarkdown|TestGenerateWeekReportWritesMarkdown' -v
```

Expected: FAIL because commands and report package do not exist.

- [ ] **Step 4: Implement concept note generator**

Append to `app/internal/vault/generator.go`:

```go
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
```

- [ ] **Step 5: Implement note command**

Create `app/internal/cli/note.go`:

```go
package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/vault"
	"github.com/spf13/cobra"
)

func newNoteCommand(cfg app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "note", Short: "Work with Obsidian notes"}
	newCmd := &cobra.Command{Use: "new", Short: "Create a note"}
	newCmd.AddCommand(newConceptNoteCommand(cfg))
	cmd.AddCommand(newCmd)
	return cmd
}

func newConceptNoteCommand(cfg app.Config) *cobra.Command {
	var topic string
	cmd := &cobra.Command{
		Use:   "concept TITLE",
		Short: "Create a concept note",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := vault.CreateConceptNote(cfg.Root, args[0], topic)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created note %s\n", path)
			return nil
		},
	}
	cmd.Flags().StringVar(&topic, "topic", "general", "knowledge base topic")
	return cmd
}
```

Register in `app/internal/cli/root.go`:

```go
cmd.AddCommand(newNoteCommand(cfg))
```

- [ ] **Step 6: Implement weekly report generator**

Create `app/internal/report/week.go`:

```go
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
```

- [ ] **Step 7: Implement report command**

Create `app/internal/cli/report.go`:

```go
package cli

import (
	"fmt"
	"strings"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/report"
	"github.com/spf13/cobra"
)

func newReportCommand(cfg app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "report", Short: "Generate reports"}
	cmd.AddCommand(newReportWeekCommand(cfg))
	return cmd
}

func newReportWeekCommand(cfg app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "week MODULE_ID",
		Short: "Generate weekly module report",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			path, err := report.GenerateWeek(cfg.Root, manifest, state, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Generated report %s\n", path)
			return nil
		},
	}
}
```

Register in `app/internal/cli/root.go`:

```go
cmd.AddCommand(newReportCommand(cfg))
```

- [ ] **Step 8: Run tests**

Run:

```bash
cd app
go test ./internal/cli ./internal/report -run 'TestNoteNewConceptCreatesMarkdown|TestGenerateWeekReportWritesMarkdown' -v
```

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add app/internal/cli/root.go app/internal/cli/note.go app/internal/cli/report.go app/internal/cli/note_test.go app/internal/report/week.go app/internal/report/week_test.go app/internal/vault/generator.go
git commit -m "feat: generate notes and weekly reports"
```

---

### Task 10: Git Automation Commands

**Files:**
- Modify: `app/internal/cli/root.go`
- Create: `app/internal/cli/git.go`
- Create: `app/internal/gitops/client.go`
- Test: `app/internal/gitops/client_test.go`
- Test: `app/internal/cli/git_test.go`

- [ ] **Step 1: Write failing gitops client test**

Add `app/internal/gitops/client_test.go`:

```go
package gitops

import (
	"strings"
	"testing"
)

func TestBranchNameForTask(t *testing.T) {
	got := BranchName("task/", "W01-T01", "Directory analyzer bash script")
	want := "task/W01-T01-directory-analyzer-bash-script"
	if got != want {
		t.Fatalf("BranchName = %q, want %q", got, want)
	}
}

func TestManualPRCommands(t *testing.T) {
	got := ManualPRCommands("task/W01-T01-directory-analyzer-bash-script", "main", "W01-T01")
	for _, want := range []string{
		"git push -u origin task/W01-T01-directory-analyzer-bash-script",
		"gh pr create --base main --head task/W01-T01-directory-analyzer-bash-script --title W01-T01",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("ManualPRCommands = %q, want %q", got, want)
		}
	}
}
```

- [ ] **Step 2: Write failing CLI git test**

Add `app/internal/cli/git_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestGitBranchTaskPrintsBranchNameWithDryRun(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"git", "branch-task", "W01-T01", "--dry-run"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("git branch-task returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "task/W01-T01-directory-analyzer-bash-script") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run:

```bash
cd app
go test ./internal/gitops ./internal/cli -run 'TestBranchNameForTask|TestManualPRCommands|TestGitBranchTaskPrintsBranchNameWithDryRun' -v
```

Expected: FAIL because gitops and git command are not implemented.

- [ ] **Step 4: Implement gitops client**

Create `app/internal/gitops/client.go`:

```go
package gitops

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type Client struct {
	Root string
}

func BranchName(prefix string, taskID string, title string) string {
	slug := strings.ToLower(title)
	re := regexp.MustCompile(`[^a-z0-9]+`)
	slug = strings.Trim(re.ReplaceAllString(slug, "-"), "-")
	return prefix + taskID + "-" + slug
}

func ManualPRCommands(branch string, base string, title string) string {
	return fmt.Sprintf("git push -u origin %s\ngh pr create --base %s --head %s --title %s\n", branch, base, branch, title)
}

func (c Client) RunGit(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = c.Root
	return cmd.CombinedOutput()
}

func (c Client) HasGH() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}

func (c Client) RunGH(args ...string) ([]byte, error) {
	cmd := exec.Command("gh", args...)
	cmd.Dir = c.Root
	return cmd.CombinedOutput()
}
```

- [ ] **Step 5: Implement git CLI group**

Create `app/internal/cli/git.go`:

```go
package cli

import (
	"fmt"
	"strings"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/gitops"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newGitCommand(cfg app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "git", Short: "Git and GitHub automation"}
	cmd.AddCommand(newGitBranchTaskCommand(cfg))
	cmd.AddCommand(newGitCommitProgressCommand(cfg))
	cmd.AddCommand(newGitSubmitCommand(cfg))
	return cmd
}

func newGitBranchTaskCommand(cfg app.Config) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "branch-task TASK_OR_MODULE_ID",
		Short: "Create a task branch",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			prefix := manifest.Settings.ProgressBranchPrefix
			if prefix == "" {
				prefix = "task/"
			}
			title := args[0]
			if task, ok := manifest.TaskByID(args[0]); ok {
				title = task.Title
			}
			branch := gitops.BranchName(prefix, args[0], title)
			if dryRun {
				fmt.Fprintln(cmd.OutOrStdout(), branch)
				return nil
			}
			client := gitops.Client{Root: cfg.Root}
			if out, err := client.RunGit("checkout", "-b", branch); err != nil {
				return fmt.Errorf("git checkout -b failed: %w\n%s", err, out)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created branch %s\n", branch)
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print branch name without creating it")
	return cmd
}

func newGitCommitProgressCommand(cfg app.Config) *cobra.Command {
	var message string
	var yes bool
	cmd := &cobra.Command{
		Use:   "commit-progress",
		Short: "Commit course progress files",
		RunE: func(cmd *cobra.Command, args []string) error {
			if message == "" {
				return fmt.Errorf("--message is required")
			}
			client := gitops.Client{Root: cfg.Root}
			if out, err := client.RunGit("status", "--short"); err != nil {
				return fmt.Errorf("git status failed: %w\n%s", err, out)
			} else if !yes {
				fmt.Fprintf(cmd.OutOrStdout(), "Files to commit:\n%s", out)
				return fmt.Errorf("rerun with --yes to commit")
			}
			if out, err := client.RunGit("add", "course", "workspace", "vault", "progress"); err != nil {
				return fmt.Errorf("git add failed: %w\n%s", err, out)
			}
			if out, err := client.RunGit("commit", "-m", message); err != nil {
				return fmt.Errorf("git commit failed: %w\n%s", err, out)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Committed progress: %s\n", message)
			return nil
		},
	}
	cmd.Flags().StringVar(&message, "message", "", "commit message")
	cmd.Flags().BoolVar(&yes, "yes", false, "commit without confirmation")
	return cmd
}

func newGitSubmitCommand(cfg app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "submit TASK_ID",
		Short: "Commit, push, and create a pull request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := course.Load(cfg.Root)
			if err != nil {
				return err
			}
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			task, ok := manifest.TaskByID(args[0])
			if !ok {
				return fmt.Errorf("task %s not found", args[0])
			}
			taskState := state.Modules[task.ModuleID].Tasks[task.ID]
			if taskState.Status != progress.TaskCheckPassed {
				return fmt.Errorf("task %s checks are not passed", task.ID)
			}
			client := gitops.Client{Root: cfg.Root}
			if out, err := client.RunGit("add", "course", "workspace", "vault", "progress"); err != nil {
				return fmt.Errorf("git add failed: %w\n%s", err, out)
			}
			if out, err := client.RunGit("commit", "-m", task.ID+" submission"); err != nil {
				return fmt.Errorf("git commit failed: %w\n%s", err, out)
			}
			branchBytes, err := client.RunGit("branch", "--show-current")
			if err != nil {
				return fmt.Errorf("git branch failed: %w\n%s", err, branchBytes)
			}
			branch := strings.TrimSpace(string(branchBytes))
			if out, err := client.RunGit("push", "-u", "origin", branch); err != nil {
				fmt.Fprintf(cmd.OutOrStdout(), "Manual PR commands:\n%s", gitops.ManualPRCommands(branch, manifest.Settings.DefaultBranch, task.ID))
				return fmt.Errorf("git push failed: %w\n%s", err, out)
			}
			if client.HasGH() {
				out, err := client.RunGH("pr", "create", "--base", manifest.Settings.DefaultBranch, "--head", branch, "--title", task.ID, "--body", "Course task submission")
				if err != nil {
					return fmt.Errorf("gh pr create failed: %w\n%s", err, out)
				}
				fmt.Fprint(cmd.OutOrStdout(), string(out))
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "gh not found. Manual PR commands:\n%s", gitops.ManualPRCommands(branch, manifest.Settings.DefaultBranch, task.ID))
			return nil
		},
	}
}
```

Register in `app/internal/cli/root.go`:

```go
cmd.AddCommand(newGitCommand(cfg))
```

- [ ] **Step 6: Run tests**

Run:

```bash
cd app
go test ./internal/gitops ./internal/cli -run 'TestBranchNameForTask|TestManualPRCommands|TestGitBranchTaskPrintsBranchNameWithDryRun' -v
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add app/internal/cli/root.go app/internal/cli/git.go app/internal/cli/git_test.go app/internal/gitops/client.go app/internal/gitops/client_test.go
git commit -m "feat: add git automation commands"
```

---

### Task 11: Mentor Review Command

**Files:**
- Modify: `app/internal/cli/root.go`
- Create: `app/internal/cli/mentor.go`
- Create: `app/internal/mentor/review.go`
- Test: `app/internal/mentor/review_test.go`
- Test: `app/internal/cli/mentor_test.go`

- [ ] **Step 1: Write failing mentor package test**

Add `app/internal/mentor/review_test.go`:

```go
package mentor

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestApplyReviewWritesReviewAndUpdatesState(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}

	if err := ApplyReview(root, state, Review{ModuleID: "W01", Status: "accepted", Score: 13}); err != nil {
		t.Fatalf("ApplyReview returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "progress", "mentor-reviews", "W01.yml")); err != nil {
		t.Fatalf("mentor review was not written: %v", err)
	}
	if state.Modules["W01"].Status != progress.ModuleAccepted {
		t.Fatalf("module status = %q", state.Modules["W01"].Status)
	}
	if *state.Modules["W01"].Score != 13 {
		t.Fatalf("score = %d", *state.Modules["W01"].Score)
	}
}
```

- [ ] **Step 2: Write failing mentor CLI test**

Add `app/internal/cli/mentor_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestMentorApplyReviewCommand(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"mentor", "apply-review", "W01", "--status", "accepted", "--score", "13"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("mentor apply-review returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "Applied mentor review W01 accepted 13") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run:

```bash
cd app
go test ./internal/mentor ./internal/cli -run 'TestApplyReviewWritesReviewAndUpdatesState|TestMentorApplyReviewCommand' -v
```

Expected: FAIL because mentor package and command are not implemented.

- [ ] **Step 4: Implement mentor review persistence**

Create `app/internal/mentor/review.go`:

```go
package mentor

import (
	"fmt"
	"os"
	"path/filepath"

	"cs-progress-tracker/app/internal/progress"
	"gopkg.in/yaml.v3"
)

type Review struct {
	ModuleID string `yaml:"module_id"`
	Status   string `yaml:"status"`
	Score    int    `yaml:"score"`
}

func ApplyReview(root string, state *progress.State, review Review) error {
	moduleState, ok := state.Modules[review.ModuleID]
	if !ok {
		return fmt.Errorf("module %s not found in progress state", review.ModuleID)
	}
	switch review.Status {
	case progress.ModuleAccepted, progress.ModuleNeedsChanges, progress.ModuleFailed, progress.ModuleRedo:
		moduleState.Status = review.Status
	default:
		return fmt.Errorf("unsupported mentor status %s", review.Status)
	}
	score := review.Score
	moduleState.Score = &score
	state.Modules[review.ModuleID] = moduleState
	dir := filepath.Join(root, "progress", "mentor-reviews")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(review)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, review.ModuleID+".yml"), data, 0o644); err != nil {
		return err
	}
	return progress.Save(root, state)
}
```

- [ ] **Step 5: Implement mentor CLI command**

Create `app/internal/cli/mentor.go`:

```go
package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/mentor"
	"cs-progress-tracker/app/internal/progress"
	"github.com/spf13/cobra"
)

func newMentorCommand(cfg app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "mentor", Short: "Apply mentor reviews"}
	cmd.AddCommand(newMentorApplyReviewCommand(cfg))
	return cmd
}

func newMentorApplyReviewCommand(cfg app.Config) *cobra.Command {
	var status string
	var score int
	cmd := &cobra.Command{
		Use:   "apply-review MODULE_ID",
		Short: "Apply mentor review result",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			state, err := progress.Load(cfg.Root)
			if err != nil {
				return err
			}
			review := mentor.Review{ModuleID: args[0], Status: status, Score: score}
			if err := mentor.ApplyReview(cfg.Root, state, review); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Applied mentor review %s %s %d\n", args[0], status, score)
			return nil
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "mentor status")
	cmd.Flags().IntVar(&score, "score", 0, "mentor score")
	_ = cmd.MarkFlagRequired("status")
	return cmd
}
```

Register in `app/internal/cli/root.go`:

```go
cmd.AddCommand(newMentorCommand(cfg))
```

- [ ] **Step 6: Run tests**

Run:

```bash
cd app
go test ./internal/mentor ./internal/cli -run 'TestApplyReviewWritesReviewAndUpdatesState|TestMentorApplyReviewCommand' -v
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add app/internal/cli/root.go app/internal/cli/mentor.go app/internal/cli/mentor_test.go app/internal/mentor/review.go app/internal/mentor/review_test.go
git commit -m "feat: apply mentor reviews"
```

---

### Task 12: Packaging, README, And Acceptance Scenario

**Files:**
- Modify: `app/Makefile`
- Create: `app/README.md`
- Test: `app/internal/cli/acceptance_test.go`

- [ ] **Step 1: Write failing acceptance test**

Add `app/internal/cli/acceptance_test.go`:

```go
package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/testkit"
)

func TestMVPAcceptanceFlow(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	now := func() time.Time { return time.Date(2026, 6, 3, 18, 22, 1, 0, time.UTC) }
	run := func(args ...string) {
		t.Helper()
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		cmd := NewRoot(app.Config{Root: root, Stdout: &stdout, Stderr: &stderr, Now: now})
		cmd.SetArgs(args)
		if err := cmd.ExecuteContext(context.Background()); err != nil {
			t.Fatalf("csctl %v failed: %v\nstdout=%s\nstderr=%s", args, err, stdout.String(), stderr.String())
		}
	}

	run("init")
	run("module", "start", "W01")
	run("task", "start", "W01-T01")
	run("check", "W01-T01", "--yes")
	run("report", "week", "W01")

	for _, path := range []string{
		"progress/state.yml",
		"progress/check-runs/2026-06-03T18-22-01Z-W01-T01.json",
		"progress/weekly-reports/W01.md",
		"vault/01_Modules/W01.md",
		"vault/02_Tasks/W01-T01 Directory analyzer bash script.md",
	} {
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
			t.Fatalf("%s missing after acceptance flow: %v", path, err)
		}
	}
}
```

- [ ] **Step 2: Run acceptance test to verify it fails or exposes gaps**

Run:

```bash
cd app
go test ./internal/cli -run TestMVPAcceptanceFlow -v
```

Expected: FAIL if any command registration, file path, or state transition from prior tasks is incomplete.

- [ ] **Step 3: Update Makefile with binary and validation targets**

Modify `app/Makefile`:

```makefile
.PHONY: build test fmt setup verify

build:
	go build -o bin/csctl ./cmd/csctl

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

setup:
	go mod download

verify: fmt test build
```

- [ ] **Step 4: Add CLI README**

Create `app/README.md`:

```markdown
# csctl

`csctl` is the local CLI for `cs-progress-tracker`.

## Build

```bash
cd app
make setup
make build
```

## First run

```bash
./bin/csctl --root .. init
./bin/csctl --root .. module start W01
./bin/csctl --root .. task start W01-T01
./bin/csctl --root .. check W01-T01 --yes
./bin/csctl --root .. report week W01
```

## Git submission

```bash
./bin/csctl --root .. git branch-task W01-T01
./bin/csctl --root .. git commit-progress --message "W01 progress" --yes
./bin/csctl --root .. git submit W01-T01
```

If `gh` is not installed, `git submit` prints manual PR commands.
```

- [ ] **Step 5: Run full verification**

Run:

```bash
cd app
make verify
```

Expected: PASS and `app/bin/csctl` exists.

- [ ] **Step 6: Commit**

```bash
git add app/Makefile app/README.md app/internal/cli/acceptance_test.go
git commit -m "test: cover cli mvp acceptance flow"
```

---

### Task 13: Final Manual Verification Against Spec

**Files:**
- Read: `codex_spec_cs_tracker_ru.md`
- Read: `app/README.md`
- Run: built CLI in a temp clone or temp repo created from test fixture

- [ ] **Step 1: Run all tests**

Run:

```bash
cd app
go test ./...
```

Expected: PASS.

- [ ] **Step 2: Build binary**

Run:

```bash
cd app
make build
./bin/csctl --version
```

Expected:

```text
csctl dev
```

- [ ] **Step 3: Verify top-level help lists all MVP command groups**

Run:

```bash
cd app
./bin/csctl --help
```

Expected help includes these command groups:

```text
init
status
module
task
check
note
report
git
mentor
```

- [ ] **Step 4: Verify acceptance flow from the specification**

Run from course repository root after `make build`:

```bash
./app/bin/csctl init
./app/bin/csctl module start W01
./app/bin/csctl task start W01-T01
./app/bin/csctl check W01-T01 --yes
./app/bin/csctl report week W01
./app/bin/csctl git submit W01-T01
```

Expected:

```text
progress/state.yml exists
progress/check-runs/<timestamp>-W01-T01.json exists
progress/weekly-reports/W01.md exists
vault/00_Dashboard/Course Dashboard.md exists
vault/01_Modules/W01.md exists
vault/02_Tasks/W01-T01 Directory analyzer bash script.md exists
git submit creates a PR through gh or prints manual PR commands
```

- [ ] **Step 5: Inspect generated files**

Run:

```bash
sed -n '1,120p' progress/state.yml
sed -n '1,160p' progress/weekly-reports/W01.md
find progress/check-runs -maxdepth 2 -type f | sort
find vault -maxdepth 2 -type f | sort
```

Expected:

```text
state.yml has W01 and W01-T01
weekly report has sections for work, checks, PR, mentor questions, self-review, score draft
check-runs contains one JSON result and log files when stdout/stderr were captured
vault contains dashboard, module note, task note, and concept notes created by note command
```

- [ ] **Step 6: Commit final fixes if verification changed files**

```bash
git status --short
git add app
git commit -m "chore: finalize cli mvp"
```

Skip the commit only when `git status --short` shows no changes.

---

## Plan Self-Review

- Spec coverage: CLI commands from `codex_spec_cs_tracker_ru.md` lines 216-318 are covered by Tasks 4-11; MVP scenario from lines 608-633 is covered by Task 12 and Task 13.
- Scope: web dashboard, CI workflow, and specialized check runners remain outside this CLI MVP plan as stated in Scope.
- Data consistency: manifest structs feed progress initialization, vault generation, check execution, reports, and Git branch naming through `course.Manifest`.
- Safety: command checks are limited to trusted local manifest commands and a small allowlist; `gh` is optional and never stores tokens.
