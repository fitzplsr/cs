# Agent Instructions

## Project Context

This repository currently contains planning documents for a Russian-language CS course and a future local course progress tracker.

- `cs_20_week_course_plan_ru.md` describes the 20-week CS curriculum.
- `codex_spec_cs_tracker_ru.md` describes the intended tracker application.
- `prompt.md` contains the source prompt/context that produced the planning documents.

## Working Guidelines

- Treat the Markdown documents as the current source of truth.
- Preserve Russian-language content unless the user asks for translation.
- Keep edits focused and avoid introducing implementation scaffolding unless requested.
- MCP is intentionally disabled for this directory. Use local files and shell commands for project context.

## Lesson Authoring Guidelines

- Assume first contact with the topic. A lesson for an early module must not assume the student already knows Linux, shell, Git, editors, package managers, or common project layout.
- Start from the learner's immediate situation: where they are in the terminal, what directory they should be in, what command to run first, what output to expect, and what can safely be ignored for now.
- Use community-standard baseline tools first. For Linux text search, teach grep before rg; mention non-standard alternatives only as optional later tools and only when the course runtime actually provides them.
- Every lesson should have a smooth path: why this topic matters now, the minimum concepts, concrete commands, what to do by hand, common mistakes, self-check questions, and a direct link to the practical task.
- Define terms on first use. Prefer "ветка (branch)" and then one consistent term. Avoid switching languages in headings unless the English word is the actual command or unavoidable technical term.
- Do not replace course content with external links. External resources are for deeper study after the in-app explanation is enough to attempt the task.
- Practical lessons must prepare the exact skills used by automated checks. If a task requires `find`, `grep`, exit codes, Git branches, or merge commits, the preceding lesson must show those operations on a small safe example.
- Programming lessons must include the engineering checks expected in practice: compiler command, warnings, formatter/linter/static-analysis role, runtime diagnostics where relevant, and why the checks can fail. For C++ topics, cover memory-safety risks before asking for code that may trigger them.
- Teach safe inspection before mutation: `pwd`, `ls`, `git status`, `git diff`, and small sandbox directories should appear before commands that overwrite, delete, commit, or merge.
- Avoid tool preference claims unless there is a course-level reason. If a tool is faster or nicer but not universal, present it as optional, not as the default path for a beginner.
- Highlight practical lifehacks when they reduce beginner friction, such as common terminal shortcuts, where to run commands, and how to verify a tool is installed.
- Warn explicitly about destructive commands before asking learners to delete, overwrite, reset, clean, or recursively change files. For Linux basics, explain `rm`, `rm -r`, why `rm -rf /` must never be run, and safer inspection habits before deletion.
- Explain sudo and package managers before using installation commands. Clarify when `sudo` is needed, why it is risky, and which package manager is expected for the target Linux family, for example `apt` on Ubuntu/Debian.

## Topic Update Workflow

When changing a course topic, keep the full learner path synchronized instead of editing a single file in isolation.

- Start from the module record in `course/modules/`: confirm goals, lesson order, task instructions, evidence paths, checks, resources, quiz refs, and `passing_score`.
- Update the in-app explanation in `course/lessons/` so the learner can attempt the task without relying on external links.
- Update theory checks in `course/quizzes/` whenever the lesson adds or changes required concepts. Keep the quiz `passing_score` equal to the module quiz ref.
- Update practical checks in `scripts/checks/` whenever task behavior changes. Prefer automated checks of real work over Markdown answer files.
- Update the matching `workspace/` README or starter files when the task route, expected files, or local commands change.
- Update `course/learning-lines.yml` when the topic has previous, current, or future related topics that should appear in the UI and vault.
- Treat generated vault files as outputs, not source of truth. If lesson/task/module metadata changes, verify the vault generator still links dashboard, modules, lessons, tasks, concept notes, and learning lines.
- Update README or docs only when the learner setup, runtime, Docker/systemd flow, or UI usage changes.
- Add or adjust regression tests near the changed behavior so lesson content, quiz coverage, task checks, and docs cannot drift silently.
- Before committing, run the narrow relevant test first, then `make verify`. If the local UI is running, also check that the changed lesson or quiz is visible through `http://10.0.4.115:8080`.
