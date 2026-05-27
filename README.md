# CS Progress Tracker

Локальная платформа для прохождения 20-недельного CS-курса с фиксацией прогресса в Git, Markdown/YAML/JSON и Pull Request workflow.

## Что подготовить до старта курса

Для прохождения курса нужен Linux как основная среда: установленная система, VM или WSL2. Рекомендуемый минимум: Ubuntu 22.04/24.04, 20-30 GB свободного места, стабильный доступ в интернет и привычный терминал.

Нужны аккаунт GitHub и настроенный Git:

```bash
git config --global user.name "Your Name"
git config --global user.email "you@example.com"
ssh-keygen -t ed25519 -C "you@example.com"
eval "$(ssh-agent -s)"
ssh-add ~/.ssh/id_ed25519
cat ~/.ssh/id_ed25519.pub
ssh -T git@github.com
```

Публичный ключ из `~/.ssh/id_ed25519.pub` нужно добавить в GitHub: `Settings -> SSH and GPG keys -> New SSH key`.

Базовые инструменты для старта:

- `git`, `bash`, `make`, `curl`.
- Docker Engine и Docker Compose plugin. Платформа собирает Go backend и React UI внутри Docker, поэтому Go и Node на машине ученика для старта не нужны.
- `gh` для автоматического создания Pull Request; без него `csctl` покажет ручные команды.
- Obsidian опционален: vault остается обычными Markdown-файлами и работает без приложения.

На Linux пользователь должен иметь доступ к Docker без `sudo`:

```bash
sudo usermod -aG docker "$USER"
newgrp docker
docker run --rm hello-world
```

Проверка окружения:

```bash
git --version
docker --version
docker compose version
# Опционально для Pull Request workflow на хосте:
gh --version
gh auth login
```

## Быстрый старт

```bash
make docker-build
make docker-csctl ARGS="init"
make docker-csctl ARGS="module start W00"
make docker-up HOST=0.0.0.0 PORT=8080
```

После `module start W00` открой задание в `vault/02_Tasks/` и workspace в `workspace/setup/w00-environment/`. Web UI будет доступен на `http://127.0.0.1:8080`, а из локальной сети - по IP машины, например `http://10.0.4.115:8080`.

## Первый учебный цикл

```bash
make docker-csctl ARGS="task start W00-T01"
# заполни workspace/setup/w00-environment/environment.md
# создай vault/04_Knowledge_Base/How I learn CS.md
make docker-csctl ARGS="check W00-T01 --yes"
make docker-csctl ARGS="report week W00"
```

После принятия W00 ментором:

```bash
make docker-csctl ARGS="mentor apply-review W00 --status accepted --score 4"
make docker-csctl ARGS="module start W01"
make docker-csctl ARGS="task start W01-T01"
```

## Структура

- `course/course.yml` - индекс курса.
- `course/modules/*.yml` - учебные модули и задания.
- `workspace/` - решения ученика.
- `vault/` - Obsidian-compatible заметки, создаются командой `csctl init`.
- `progress/` - состояние прогресса, результаты проверок, quiz-попытки и weekly reports.
- `scripts/checks/` - локальные автопроверки.
- `app/` - исходный код CLI `csctl`.
- `Dockerfile`, `compose.yaml` - Docker-first сборка и запуск платформы.

## Основные команды

```bash
make docker-up HOST=0.0.0.0 PORT=8080
make docker-down
make docker-logs
make docker-csctl ARGS="status"
make docker-csctl ARGS="module list"
make docker-csctl ARGS="task list --module W01"
make docker-csctl ARGS="task show W01-T01"
make docker-csctl ARGS="module start W01"
make docker-csctl ARGS="task start W01-T01"
make docker-csctl ARGS="check W01-T01 --yes"
make docker-csctl ARGS="report week W01"
make docker-csctl ARGS="git branch-task W01-T01"
```

## Для ментора

Минимальный review loop:

1. Ученик создаёт PR с изменениями в `workspace/`, `vault/`, `progress/`.
2. GitHub Actions запускает проверки для изменённых W01-файлов.
3. Ментор смотрит код, заметки и weekly report.
4. После approval можно зафиксировать результат локально:

```bash
./app/bin/csctl mentor apply-review W01 --status accepted --score 13
```

## Локальный dashboard

```bash
make docker-up
```

Открой `http://127.0.0.1:8080`.

Для доступа с другого устройства в локальной сети:

```bash
make docker-up HOST=0.0.0.0 PORT=8080
```

Открой `http://10.0.4.115:8080`.

Web UI полностью русскоязычный. В нём доступны панель курса, список модулей, материалы текущего модуля, прохождение теоретических тестов в интерфейсе, детали задачи, кнопки `Начать задачу`, `Запустить проверку`, `Сформировать отчет`, `Подготовить PR`, комментарии к задаче, личные источники, связанные темы и предпросмотр синхронизации курса.

## Автозапуск через systemd

Для постоянного локального сервера установи отдельный systemd unit. По умолчанию скрипт собирает Docker image, создает `/etc/systemd/system/cs-progress-tracker.service`, запускает `docker compose up --build`, включает автозапуск и сразу стартует сервис.

```bash
sudo scripts/install-systemd-service.sh --host 0.0.0.0 --port 8080 --user "$USER"
```

`0.0.0.0` означает, что сервер слушает все сетевые интерфейсы. После этого UI доступен с этой машины как `http://127.0.0.1:8080`, а из локальной сети по адресу машины, например `http://10.0.4.115:8080`.

Проверка и логи:

```bash
systemctl status cs-progress-tracker
journalctl -u cs-progress-tracker -f
```

Остановка и удаление unit:

```bash
sudo scripts/install-systemd-service.sh --uninstall
```

То же через Makefile:

```bash
make install-service HOST=0.0.0.0 PORT=8080
make uninstall-service
```

## Разработка платформы без Docker

Go и Node нужны только если ты дорабатываешь сам `csctl` или Web UI без Docker:

```bash
make setup
make build
./app/bin/csctl status
./app/bin/csctl serve --host 127.0.0.1 --port 8080
sudo scripts/install-systemd-service.sh --mode binary --host 127.0.0.1 --port 8080 --user "$USER"
```

## Obsidian и личный прогресс

Vault остается полезным без приложения. Начальная точка: `vault/00_Dashboard/Course Dashboard.md`. Модули, уроки, задачи, concept notes и learning lines связаны wikilinks; task note содержит разделы `Комментарии`, `Личные источники`, `Связанные темы`, `Следующие шаги`.

Теория W01 проходит внутри Web UI: ученик читает уроки в блоке `Материалы модуля` и отвечает на quiz-вопросы через radio-кнопки. Практика проверяется автоматизированно: например, `W01-T02` инспектирует настоящий локальный Git-репозиторий, а не файл с письменными ответами.

Рекомендуемый Git workflow: основной курс и приложение живут в `main`, ученик работает в отдельной ветке `student/<name>` или `progress/<github>`. Синхронизация курса из `main` выполняется через Web UI по явному действию `Синхронизировать курс`; dirty working tree нужно сначала закоммитить или убрать в stash.
