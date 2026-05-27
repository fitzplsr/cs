# Docker-first Runtime Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make Docker the default build/run path so students do not need local Go or Node for the platform.

**Architecture:** Add a root multi-stage Dockerfile, Compose service with bind-mounted repository data, Docker Makefile targets, and Docker-mode systemd unit generation. Keep binary-mode systemd as a developer fallback.

**Tech Stack:** Docker, Docker Compose plugin, Bash, Make, Go binary, React/Vite build.

---

## Files

- Create: `Dockerfile` for multi-stage Web UI and `csctl` build.
- Create: `.dockerignore` to avoid sending local generated/user data into Docker build context.
- Create: `compose.yaml` for `cs-tracker` service.
- Create: `scripts/checks/docker/compose-config.sh` for Compose syntax validation.
- Modify: `Makefile` with Docker targets and Docker checks in `verify`.
- Modify: `scripts/install-systemd-service.sh` to default to Docker mode and retain `--mode binary`.
- Modify: `scripts/checks/systemd/install-systemd-service.sh` to verify Docker-mode unit and binary fallback.
- Modify: `README.md` and `app/README.md` to describe Docker-first usage.

## Tasks

### Task 1: Docker Build And Compose Files

- [ ] Add `.dockerignore` excluding `.git`, `app/bin`, `app/web/node_modules`, `app/web/dist`, `progress`, `workspace`, `vault`, and local temporary files.
- [ ] Add `Dockerfile` with `node:20-bookworm-slim` Web UI build stage, `golang:1.22-bookworm` Go build stage, and `node:20-bookworm-slim` runtime with `bash`, `git`, `make`, `curl`, `openssh-client`, `python3`, `g++`, Go toolchain copied from the Go build stage, and `csctl`.
- [ ] Add `compose.yaml` service `cs-tracker` with repo bind mount at `/course`, `csctl` entrypoint, default `serve` command, host/port env interpolation, and UID/GID interpolation.
- [ ] Run `docker compose config` and fix syntax errors.

### Task 2: Makefile Docker Targets

- [ ] Add variables `COMPOSE`, `CS_TRACKER_IMAGE`, `CS_TRACKER_UID`, `CS_TRACKER_GID`, `HOST`, and `PORT`.
- [ ] Add targets `docker-build`, `docker-up`, `docker-down`, `docker-logs`, `docker-csctl`, and `check-docker-config`.
- [ ] Add `check-docker-config` to root `verify` after `make -C app verify`.
- [ ] Run `make check-docker-config`.

### Task 3: systemd Installer Docker Mode

- [ ] Update `scripts/checks/systemd/install-systemd-service.sh` first so it expects Docker-mode unit fields: `Environment=CS_TRACKER_HOST=...`, `Environment=CS_TRACKER_PORT=...`, `Environment=CS_TRACKER_UID=...`, `ExecStart=<docker> compose ... up --build`, and `ExecStop=<docker> compose ... down`.
- [ ] Run the systemd check and confirm it fails against the current binary-mode installer.
- [ ] Update `scripts/install-systemd-service.sh` with `--mode docker|binary`, default `docker`.
- [ ] In Docker mode, validate Docker Compose, write the Compose-based unit, and optionally run `docker compose build`.
- [ ] In binary mode, preserve the existing local binary unit behavior.
- [ ] Run the systemd check and confirm it passes.

### Task 4: Docker-first Documentation

- [ ] Update `README.md` prerequisites: remove Go/Node from required student setup, keep Docker + Compose plugin, GitHub, SSH, Git, editor/Obsidian optional.
- [ ] Update quick start to use `make docker-up` and `make docker-csctl ARGS="..."`.
- [ ] Update systemd section to install Docker Compose unit by default.
- [ ] Move local Go/Node instructions into a developer-only section.
- [ ] Update `app/README.md` to describe Docker-first root commands and binary fallback.

### Task 5: Verification And Commit

- [ ] Run `make verify`.
- [ ] Run `docker compose config`.
- [ ] Run `docker build -t cs-progress-tracker:local .`.
- [ ] Run a smoke test on a non-conflicting port with `docker compose up`, `curl /api/dashboard`, and `docker compose run --rm cs-tracker status` or `init`.
- [ ] Commit all Docker-first changes.
