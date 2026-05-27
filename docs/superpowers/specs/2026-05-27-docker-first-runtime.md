# Docker-first Runtime Design

## Goal

Начальный путь ученика не должен требовать локальной установки Go и Node. На хосте остаются Linux, Git/GitHub/SSH и Docker с Compose plugin; сборка Web UI и `csctl` выполняется внутри Docker.

## User Workflow

Ученик клонирует репозиторий, настраивает GitHub SSH key, устанавливает Docker и запускает:

```bash
make docker-up
```

После этого Web UI доступен на `http://127.0.0.1:8080` и, при `HOST=0.0.0.0`, из локальной сети. CLI-команды выполняются без локального Go/Node:

```bash
make docker-csctl ARGS="init"
make docker-csctl ARGS="module start W00"
make docker-csctl ARGS="check W00-T01 --yes"
```

## Architecture

Root `Dockerfile` использует multi-stage build: Node stage собирает React/Vite UI, Go stage собирает `csctl` с embedded static assets, runtime stage содержит готовый бинарь, Node 20, Go toolchain и базовые учебные инструменты. Runtime image работает с репозиторием через bind mount `/course`, поэтому `workspace/`, `vault/` и `progress/` остаются обычными файлами на машине ученика.

`compose.yaml` описывает сервис `cs-tracker`, который запускает `csctl --root /course serve --host 0.0.0.0 --port 8080`. UID/GID прокидываются через environment, чтобы файлы, созданные контейнером, принадлежали пользователю хоста.

## systemd

`scripts/install-systemd-service.sh` по умолчанию устанавливает system-level unit, который запускает Docker Compose, а не локальный бинарь. Unit задает `CS_TRACKER_UID`, `CS_TRACKER_GID`, `CS_TRACKER_HOST`, `CS_TRACKER_PORT`, `WorkingDirectory` и `ExecStart=docker compose ... up --build`.

Локальный binary-mode остается доступным как developer escape hatch через `--mode binary`, но README для ученика описывает Docker mode.

## Documentation

Root README становится Docker-first:

- обязательны Linux, Git, GitHub SSH, Docker + Compose plugin;
- Go и Node нужны только для разработки платформы без Docker;
- быстрый старт использует `make docker-up` и `make docker-csctl`;
- systemd autostart запускает Docker Compose.

## Verification

Проверки:

- shell-check test для generated systemd unit в Docker mode;
- `docker compose config`;
- `docker build`;
- smoke test: `docker compose up` на тестовом порту, `GET /api/dashboard`, `docker-csctl` для `init`/`module start W00`.
