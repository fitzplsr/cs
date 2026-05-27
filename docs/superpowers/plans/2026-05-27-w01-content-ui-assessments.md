# W01 Content UI Assessments Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the W01 vertical slice where lesson content is available in the Web UI, theory is checked through UI quizzes, and Git practice is checked automatically.

**Architecture:** Course modules reference lesson markdown and quiz YAML files. The Go backend loads and evaluates those assets, the server exposes lesson/quiz endpoints, the React UI renders materials and quiz forms, and the vault generator mirrors lessons into Obsidian notes.

**Tech Stack:** Go, YAML, net/http, React, TypeScript, Vitest, Bash, Docker.

---

## File Structure

- Modify `app/internal/course/model.go`: add `Lesson` and `QuizRef` metadata to modules.
- Create `app/internal/course/lesson.go`: lesson lookup and safe content loading.
- Create `app/internal/course/quiz.go`: quiz YAML loading, public quiz projection, result evaluation and persistence.
- Modify `app/internal/course/loader_test.go` and add `app/internal/course/quiz_test.go`: course data tests.
- Modify `app/internal/server/viewmodels.go`: expose lessons and quizzes in module views.
- Modify `app/internal/server/api.go`: add lesson and quiz endpoints.
- Modify `app/internal/server/api_test.go`: API coverage for lessons and UI quiz flow.
- Modify `app/web/src/types.ts`: lesson and quiz DTOs.
- Modify `app/web/src/api.ts`: lesson and quiz client functions.
- Create `app/web/src/components/LearningMaterials.tsx`: module lesson/quiz UI.
- Modify `app/web/src/components/DashboardPane.tsx`: include learning materials in module panel.
- Modify `app/web/src/App.test.tsx` and `app/web/src/api.test.ts`: frontend coverage.
- Modify `app/internal/vault/generator.go` and `app/internal/vault/generator_test.go`: write lesson notes and module links.
- Add `course/lessons/W01/*.md`: internal Russian W01 lessons.
- Add `course/quizzes/W01-linux-git.yml`: theory quiz.
- Modify `course/modules/W01-linux-git.yml`: connect lessons/quizzes and rewrite `W01-T02`.
- Modify `scripts/checks/linux/w01-git-branching.sh`: verify real Git practice.

## Tasks

### Task 1: Course Lesson And Quiz Model

**Files:**
- Modify: `app/internal/course/model.go`
- Create: `app/internal/course/lesson.go`
- Create: `app/internal/course/quiz.go`
- Test: `app/internal/course/loader_test.go`
- Test: `app/internal/course/quiz_test.go`

- [ ] **Step 1: Write failing course tests**

Add tests that expect `course.Load` to expose W01 lessons and quiz refs, `LoadLessonContent` to load markdown, `PublicQuiz` to hide answers, and `EvaluateQuiz` to score answers.

- [ ] **Step 2: Run tests to verify RED**

Run: `go test ./internal/course -count=1`

Expected: compile failure or failing tests because lesson and quiz APIs do not exist.

- [ ] **Step 3: Add minimal course model implementation**

Add `Lesson`, `QuizRef`, quiz data types, lookup helpers, safe path loading, public projection, scoring, and `SaveQuizResult`.

- [ ] **Step 4: Run tests to verify GREEN**

Run: `go test ./internal/course -count=1`

Expected: all `course` tests pass.

### Task 2: Lesson And Quiz API

**Files:**
- Modify: `app/internal/server/viewmodels.go`
- Modify: `app/internal/server/api.go`
- Test: `app/internal/server/api_test.go`

- [ ] **Step 1: Write failing API tests**

Add tests for:

- `GET /api/dashboard` includes `lessons` and `quizzes` in module JSON.
- `GET /api/lessons/W01-L01` returns lesson content.
- `GET /api/quizzes/W01-Q01` returns questions without `answer`.
- `POST /api/quizzes/W01-Q01/submit` returns score and writes `progress/quizzes/W01-Q01.json`.

- [ ] **Step 2: Run tests to verify RED**

Run: `go test ./internal/server -count=1`

Expected: new tests fail with missing fields or `404`.

- [ ] **Step 3: Implement endpoints and viewmodels**

Map module lesson/quiz metadata to JSON, add `/api/lessons/` and `/api/quizzes/` handlers, decode quiz submissions, evaluate with `course.EvaluateQuiz`, and save results under `progress/quizzes/`.

- [ ] **Step 4: Run tests to verify GREEN**

Run: `go test ./internal/server -count=1`

Expected: all `server` tests pass.

### Task 3: Web UI Materials And Quiz Flow

**Files:**
- Modify: `app/web/src/types.ts`
- Modify: `app/web/src/api.ts`
- Create: `app/web/src/components/LearningMaterials.tsx`
- Modify: `app/web/src/components/DashboardPane.tsx`
- Modify: `app/web/src/App.test.tsx`
- Modify: `app/web/src/api.test.ts`
- Modify: `app/web/src/styles.css`

- [ ] **Step 1: Write failing frontend tests**

Add tests that render `Материалы модуля`, load a lesson, show quiz options, submit selected answers, and display a result.

- [ ] **Step 2: Run tests to verify RED**

Run: `cd app/web && npm test -- --run`

Expected: frontend tests fail because the materials component and API helpers do not exist.

- [ ] **Step 3: Implement UI**

Add typed API helpers, render lesson and quiz lists, fetch selected content on demand, submit answers from radio controls, and display Russian result text.

- [ ] **Step 4: Run tests to verify GREEN**

Run: `cd app/web && npm test -- --run`

Expected: all frontend tests pass.

### Task 4: Vault Lesson Notes

**Files:**
- Modify: `app/internal/vault/generator.go`
- Test: `app/internal/vault/generator_test.go`

- [ ] **Step 1: Write failing vault test**

Assert that base vault generation creates `vault/03_Lessons/W01-L01 Terminal and files.md` and module notes link to W01 lessons.

- [ ] **Step 2: Run tests to verify RED**

Run: `go test ./internal/vault -count=1`

Expected: test fails because lesson notes are not generated.

- [ ] **Step 3: Implement lesson note generation**

Create `vault/03_Lessons`, copy lesson markdown into lesson notes with frontmatter, and add lesson links to module notes.

- [ ] **Step 4: Run tests to verify GREEN**

Run: `go test ./internal/vault -count=1`

Expected: all vault tests pass.

### Task 5: W01 Content And Automated Git Practice

**Files:**
- Add: `course/lessons/W01/01-terminal-and-files.md`
- Add: `course/lessons/W01/02-streams-exit-codes-pipes.md`
- Add: `course/lessons/W01/03-shell-scripts.md`
- Add: `course/lessons/W01/04-git-object-model.md`
- Add: `course/lessons/W01/05-branches-merge-review.md`
- Add: `course/quizzes/W01-linux-git.yml`
- Modify: `course/modules/W01-linux-git.yml`
- Modify: `scripts/checks/linux/w01-git-branching.sh`

- [ ] **Step 1: Write/update content files**

Add self-contained Russian explanations for terminal, streams, shell scripts, Git object model, branches, merge and review workflow. Add a W01 quiz with multiple-choice questions.

- [ ] **Step 2: Replace W01-T02**

Rewrite task instructions to require a real repository in `workspace/linux/w01-git-branching/repo`, a feature branch, at least three commits, merge into the main branch, `notes.md`, `release.md`, and clean working tree.

- [ ] **Step 3: Replace checker**

Use `git -C repo` to verify `.git`, branch existence, merge ancestry, merge commit, required files, minimum commit count, and clean working tree.

- [ ] **Step 4: Smoke test checker**

Run a temporary successful Git workflow and then `bash scripts/checks/linux/w01-git-branching.sh` from `workspace/linux/w01-git-branching`.

Expected: checker exits 0 for valid workflow and exits non-zero for missing merge.

### Task 6: Full Verification And Docker Restart

**Files:**
- No production edits expected unless verification exposes a defect.

- [ ] **Step 1: Run targeted tests**

Run:

```bash
cd app && go test ./internal/course ./internal/server ./internal/vault -count=1
cd app/web && npm test -- --run
```

- [ ] **Step 2: Run full verification**

Run: `make verify`

Expected: all Go tests, frontend tests, and shell checks pass.

- [ ] **Step 3: Rebuild and restart Docker UI**

Run:

```bash
CS_TRACKER_UID=$(id -u) CS_TRACKER_GID=$(id -g) CS_TRACKER_HOST=10.0.4.115 CS_TRACKER_PORT=8080 docker compose up -d --build
```

- [ ] **Step 4: Smoke test live API**

Run:

```bash
curl -fsS http://10.0.4.115:8080/api/dashboard
curl -fsS http://10.0.4.115:8080/api/lessons/W01-L01
curl -fsS http://10.0.4.115:8080/api/quizzes/W01-Q01
```

Expected: dashboard includes materials, lesson content returns Russian text, quiz response contains no answer keys.
