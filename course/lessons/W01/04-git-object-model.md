# Git с нуля: repository, working tree, index, commit

## Зачем это сейчас

Git нужен, чтобы хранить историю изменений. В этой неделе важно не просто запомнить слова working tree, index и commit, а руками увидеть, как файл проходит путь от изменения до сохраненной истории.

Важное различие: репозиторий курса уже является Git-репозиторием. В W01-T02 ты создашь отдельный учебный репозиторий внутри `workspace/linux/w01-git-branching/repo`. Это маленькая песочница для практики Git. Она находится внутри курса как директория, но у нее будет своя папка `.git` и своя история.

## Создание локального репозитория

Команда:

```bash
git init -b main repo
```

создает директорию `repo` и инициализирует внутри нее Git-репозиторий с основной веткой `main`.

Перед первым commit Git должен знать имя и email автора:

```bash
cd repo
git config user.name "Student"
git config user.email "student@example.local"
```

Это локальная настройка только для этого учебного репозитория. Она не регистрирует аккаунт GitHub и ничего не отправляет в интернет.

## Три состояния

Git удобно понимать через три слоя:

- working tree: файлы в директории прямо сейчас;
- index, или staging area: подготовленный снимок будущего commit;
- commit: сохраненный снимок в истории.

Сначала файл появляется в working tree:

```bash
printf "first notes\n" > notes.md
git status
```

Потом ты добавляешь его в index:

```bash
git add notes.md
git status
```

Потом создаешь commit из того, что лежит в index:

```bash
git commit -m "add git notes"
git status
```

Commit не обязан включать все файлы из директории. Он включает только подготовленные изменения.

## Как смотреть изменения безопасно

Эти команды ничего не удаляют и не изменяют:

```bash
git status
git diff
git diff --cached
git log --oneline
```

`git diff` показывает изменения в working tree, которые еще не подготовлены. `git diff --cached` показывает изменения в index, которые попадут в следующий commit. `git log --oneline` показывает историю.

Перед commit полезно смотреть:

```bash
git status
git diff
git diff --cached
```

Так ты видишь, что изменено, что уже подготовлено и что именно будет сохранено.

## Что сделать руками

Выполни маленький Git-сценарий в песочнице:

```bash
cd /home/student/cs/workspace/linux
mkdir -p w01-git-sandbox
cd w01-git-sandbox
git init -b main repo
cd repo
git config user.name "Student"
git config user.email "student@example.local"
git status
printf "first notes\n" > notes.md
git status
git diff
git add notes.md
git status
git diff --cached
git commit -m "add git notes"
git log --oneline
```

После каждого шага читай вывод. Цель не в скорости, а в том, чтобы увидеть переход working tree -> index -> commit.

## Частые ошибки

- Запускают `git add` или `git commit` не внутри учебного `repo`.
- Думают, что `git add` создает commit. На самом деле он только готовит index.
- Не настраивают `user.name` и `user.email`, поэтому commit не создается.
- Используют опасные команды вроде `git reset --hard`, не проверив `git status`.

## Проверь себя

- Что создает `git init -b main repo`?
- Чем working tree отличается от index?
- Из чего создается commit?
- Что показывает `git diff --cached`?
- Почему учебный repo для W01-T02 отделен от репозитория курса?

## Связь с практикой

W01-T02 будет проверять настоящий Git-репозиторий. Автопроверка увидит не твои письменные объяснения, а фактическую историю: есть ли commit, есть ли ветка, был ли merge, чистый ли working tree. Поэтому сначала добейся уверенного понимания `status`, `add`, `commit`, `log`.
