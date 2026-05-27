# CS Progress Tracker

Локальная платформа для прохождения 20-недельного CS-курса с фиксацией прогресса в Git, Markdown/YAML/JSON и Pull Request workflow.

## Быстрый старт

```bash
make setup
make build
make init
make start-w00
```

После `make start-w00` открой задание в `vault/02_Tasks/` и workspace в `workspace/setup/w00-environment/`.

## Первый учебный цикл

```bash
./app/bin/csctl task start W00-T01
# заполни workspace/setup/w00-environment/environment.md
# создай vault/04_Knowledge_Base/How I learn CS.md
./app/bin/csctl check W00-T01 --yes
./app/bin/csctl report week W00
```

После принятия W00 ментором:

```bash
./app/bin/csctl mentor apply-review W00 --status accepted --score 4
./app/bin/csctl module start W01
./app/bin/csctl task start W01-T01
```

## Структура

- `course/course.yml` - индекс курса.
- `course/modules/*.yml` - учебные модули и задания.
- `workspace/` - решения ученика.
- `vault/` - Obsidian-compatible заметки, создаются командой `csctl init`.
- `progress/` - состояние прогресса, результаты проверок и weekly reports.
- `scripts/checks/` - локальные автопроверки.
- `app/` - исходный код CLI `csctl`.

## Основные команды

```bash
./app/bin/csctl status
./app/bin/csctl module list
./app/bin/csctl task list --module W01
./app/bin/csctl task show W01-T01
./app/bin/csctl module start W01
./app/bin/csctl task start W01-T01
./app/bin/csctl check W01-T01 --yes
./app/bin/csctl report week W01
./app/bin/csctl git branch-task W01-T01
./app/bin/csctl git submit W01-T01
./app/bin/csctl serve --port 8080
./app/bin/csctl serve --host 10.0.4.115 --port 8080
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
./app/bin/csctl serve --port 8080
```

Открой `http://127.0.0.1:8080`.

Для доступа с другого устройства в локальной сети:

```bash
./app/bin/csctl serve --host 10.0.4.115 --port 8080
```

Открой `http://10.0.4.115:8080`.

Web UI полностью русскоязычный. В нём доступны панель курса, список модулей, детали задачи, кнопки `Начать задачу`, `Запустить проверку`, `Сформировать отчет`, `Подготовить PR`, комментарии к задаче, личные источники, связанные темы и предпросмотр синхронизации курса.

## Obsidian и личный прогресс

Vault остается полезным без приложения. Начальная точка: `vault/00_Dashboard/Course Dashboard.md`. Модули, задачи, concept notes и learning lines связаны wikilinks; task note содержит разделы `Комментарии`, `Личные источники`, `Связанные темы`, `Следующие шаги`.

Рекомендуемый Git workflow: основной курс и приложение живут в `main`, ученик работает в отдельной ветке `student/<name>` или `progress/<github>`. Синхронизация курса из `main` выполняется через Web UI по явному действию `Синхронизировать курс`; dirty working tree нужно сначала закоммитить или убрать в stash.
