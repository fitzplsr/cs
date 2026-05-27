# Git branches, merge и рабочий цикл

## Зачем это сейчас

После первого commit нужно понять ветки. Ветка позволяет делать изменение отдельно от основной линии. В реальных проектах это основа Pull Request workflow. В W01-T02 ты сделаешь локальную feature-ветку, добавишь commit и сольешь ее обратно в `main` или `master`.

## Что такое branch

Branch - это имя, которое указывает на commit. Это не копия всей директории проекта. Когда ты создаешь новый commit на ветке, указатель ветки переезжает на новый commit.

Посмотреть текущую ветку:

```bash
git branch
```

Создать ветку и перейти на нее:

```bash
git switch -c feature/git-notes
```

Теперь новые commit будут попадать в `feature/git-notes`, пока ты находишься на этой ветке.

## Минимальный цикл с веткой

Пример:

```bash
git switch -c feature/git-notes
printf "branch notes\n" >> notes.md
git add notes.md
git commit -m "expand git notes"
git log --oneline --decorate --graph --all
```

`--decorate` показывает имена веток рядом с commit. `--graph` рисует простую схему истории. `--all` показывает не только текущую ветку.

## Merge

Merge объединяет изменения из одной ветки в другую. Для W01-T02 нужно вернуться на основную ветку и влить feature-ветку:

```bash
git switch main
git merge --no-ff feature/git-notes -m "merge git notes"
```

Если основная ветка называется `master`, используй `git switch master`.

Флаг `--no-ff` просит Git создать отдельный merge commit. Это полезно в учебной задаче: автопроверка может увидеть факт merge в истории.

## Конфликты

Конфликт возникает, когда Git не может автоматически совместить изменения. Например, две ветки изменили одну и ту же строку. Тогда `git status` покажет конфликтующие файлы, а внутри файла появятся маркеры:

```text
<<<<<<< HEAD
текущая версия
=======
версия из другой ветки
>>>>>>> feature/git-notes
```

Нужно вручную оставить итоговый текст, удалить маркеры, выполнить `git add` и завершить merge. В W01-T02 можно пройти без конфликтов, если менять разные файлы или аккуратно добавлять строки.

## Чистый working tree

После завершения работы проверь:

```bash
git status --porcelain
```

Если команда ничего не вывела, working tree чистый: нет незакоммиченных изменений и untracked-файлов. Автопроверка W01-T02 требует именно это состояние.

## Что сделать руками

Продолжи репозиторий из прошлого урока:

```bash
cd /home/student/cs/workspace/linux/w01-git-sandbox/repo
git switch -c feature/git-notes
printf "branch notes\n" >> notes.md
git add notes.md
git commit -m "expand git notes"
git switch main
printf "release checklist\n" > release.md
git add release.md
git commit -m "add release checklist"
git merge --no-ff feature/git-notes -m "merge git notes"
git log --oneline --decorate --graph --all
git status --porcelain
```

Если последняя команда ничего не вывела, репозиторий в чистом состоянии.

## Частые ошибки

- Создали ветку, но забыли сделать на ней commit.
- Сделали fast-forward merge без merge commit, хотя задание просит отдельный merge commit.
- Остался незакоммиченный файл после merge.
- Работали не в `workspace/linux/w01-git-branching/repo`, а в другой песочнице.
- Удалили ветку до проверки и потом не могут понять историю.

## Проверь себя

- Что такое branch в Git?
- Как создать ветку `feature/git-notes`?
- Зачем в учебной задаче нужен `--no-ff`?
- Что означает пустой вывод `git status --porcelain`?
- Какая команда показывает историю всех веток в виде графа?

## Связь с практикой

W01-T02 проверяет такой же цикл: создать repo, сделать commit в основной ветке, сделать commit в feature-ветке, вернуться в основную ветку, сделать merge commit и оставить чистый working tree. Если этот урок пройден руками, задание становится повторением понятного сценария, а не набором случайных команд.
