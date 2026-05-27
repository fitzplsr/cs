# Web UI Design

## Цель

Реализовать локальный Web UI для `cs-progress-tracker`, который совмещает ежедневный dashboard ученика и command center для основных действий: старт задания, запуск проверки, генерация отчета и подготовка сдачи. Source of truth остается в файлах репозитория: `course/*.yml`, `progress/*.yml`, `progress/check-runs/*.json`, `vault/**/*.md`.

## Утвержденный подход

Выбран гибрид вариантов A+C: **Learner Workbench + Command Center**.

UI должен быть полезен как первый экран после запуска `csctl serve`: ученик видит состояние курса, текущий модуль, активные задачи, последние проверки и может выполнить основные команды без переключения в терминал. При этом Web UI не заменяет редактор кода, Obsidian или GitHub; он оркестрирует уже существующие CLI/backend-возможности.

Весь пользовательский интерфейс должен быть на русском языке: навигация, заголовки, кнопки, статусы, пустые состояния, сообщения об ошибках, подсказки и подтверждения действий. Технические идентификаторы (`W01`, `W01-T01`, `check-run`, пути файлов, Git/GitHub термины) остаются как есть, если перевод ухудшает точность.

## Scope первого релиза

Входит:

- Панель со сводкой: текущий модуль, счетчики статусов модулей и задач, активные задачи, упавшие проверки, задачи на ревью ментора.
- Раздел модулей: список модулей, статусы, цели, prerequisites, resources, список задач.
- Детали задачи: инструкции, workspace path, evidence paths, check commands, последний check-run.
- API действий и кнопки: `Начать задачу`, `Запустить проверку`, `Сформировать отчет`, `Подготовить PR`.
- Сводка отчетов и ревью: ссылки на недельные отчеты, mentor review файлы и последние check-runs.
- Статическая React + TypeScript + Vite сборка, обслуживаемая через `csctl serve`.
- Русскоязычный UI copy для всех видимых элементов.

Не входит в первый релиз:

- Редактор кода в браузере.
- Полноценный Obsidian viewer/search.
- Live streaming logs; UI показывает результат команды после завершения.
- Авторизация и multi-user режим; dashboard локальный, bind-address контролирует пользователь.
- Автоматическая оценка эссе или system design без ментора.

## Архитектура

Frontend живет в `app/web` как React + TypeScript + Vite приложение. Go-сервер в `app/internal/server` обслуживает API под `/api/*` и static assets для SPA. Для разработки допустим Vite dev server, но основной пользовательский путь остается `make build` и `csctl serve --host 10.0.4.115 --port 8080`.

Backend не вводит новую базу данных. Он читает текущие структуры через существующие пакеты `course`, `progress`, `checks`, `report`, `gitops`, `mentor` и возвращает JSON view models, удобные для UI. Команды из UI вызывают те же доменные функции, что CLI, чтобы не появилось второе поведение.

## Backend API

Минимальные endpoints:

- `GET /api/dashboard` возвращает summary курса, current module, modules, active tasks, failed tasks, pending review tasks, recent check-runs.
- `GET /api/modules` возвращает полный список модулей с goals/resources/tasks/status.
- `GET /api/tasks/{taskID}` возвращает детали задания, статус, evidence, checks, последний check-run.
- `POST /api/tasks/{taskID}/start` стартует задачу и создает workspace/note.
- `POST /api/tasks/{taskID}/check` запускает проверки задачи и возвращает check result.
- `POST /api/modules/{moduleID}/report` генерирует weekly report.
- `POST /api/tasks/{taskID}/submit` вызывает Git/GitHub submit flow; если `gh` недоступен, возвращает manual instructions.

Ошибки API возвращаются как JSON:

```json
{
  "error": {
    "message": "module W02 is locked",
    "code": "invalid_state"
  }
}
```

## Frontend Layout

Desktop layout:

- Верхняя навигация: `Панель`, `Модули`, `Отчеты`, `Ревью`.
- Левая колонка: компактный список модулей с русскими бейджами статусов и выделением текущего модуля.
- Основная область: сводка текущего модуля, индикаторы прогресса и счетчики, активные задачи, детали выбранной задачи.
- Правая панель действий: контекстные действия для выбранного модуля/задания, последний результат проверки, ссылки на созданные файлы.

Mobile layout:

- Верхняя навигация сворачивается в табы с русскими названиями.
- Колонка модулей становится горизонтальным переключателем.
- Панель действий перемещается под детали задачи.
- Фиксированные размеры контролов сохраняют стабильную верстку при смене статусов и текстов кнопок.

Основные кнопки: `Начать задачу`, `Запустить проверку`, `Сформировать отчет`, `Подготовить PR`. Статусы отображаются по-русски рядом с исходным машинным значением, если это помогает: например `активен`, `ожидает ревью`, `проверка не прошла`.

Визуальный стиль: спокойный рабочий инструмент, плотный, но читаемый интерфейс без маркетингового hero-блока и декоративных gradient/orb фонов. Цвета должны различать статусы, но не превращать интерфейс в одноцветную палитру.

## Data Flow

1. User opens `csctl serve`.
2. SPA loads and calls `GET /api/dashboard`.
3. User selects a module/task; UI fetches task detail as needed.
4. User clicks an action button.
5. Frontend disables the action, posts to the relevant endpoint, then refreshes dashboard/task data.
6. Backend writes the same files CLI writes: `progress/state.yml`, `progress/check-runs/*.json`, `vault/**/*.md`, reports and Git metadata as applicable.

## Error Handling

- Locked module/task actions return 409-style invalid state JSON.
- Check command failures return HTTP 200 with `status: failed` when the request itself succeeded, and include paths to stdout/stderr logs.
- System errors, malformed manifests and filesystem failures return HTTP 500 with concise JSON message.
- Frontend shows inline action errors in Russian in the right pane and keeps previous dashboard data visible.

## Testing

Backend:

- Handler tests for dashboard/modules/task JSON.
- Action tests for task start, check, report and submit fallback.
- Existing CLI tests remain authoritative for shared behavior.

Frontend:

- Component tests for dashboard rendering, task selection and action states.
- API client tests for success/error normalization.
- Tests should assert key Russian labels: `Панель`, `Модули`, `Начать задачу`, `Запустить проверку`, `Сформировать отчет`.
- Build verification through `npm run build`.

End-to-end:

- Fresh repo scenario: `make build`, `csctl init`, `csctl serve`, API dashboard available, start/check W00/W01 through API.
- Manual browser verification with screenshots for desktop and mobile viewports before claiming UI complete.
