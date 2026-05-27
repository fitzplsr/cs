# Git branches, merge и review workflow

## Branch

Branch — это имя, которое указывает на commit. Когда ты делаешь новый commit на ветке, указатель ветки передвигается вперед. Это легкая операция: Git не копирует весь проект для каждой ветки.

Создать и перейти на ветку:

```bash
git switch -c feature/git-notes
```

Посмотреть ветки:

```bash
git branch
git log --oneline --decorate --graph --all
```

Ветка нужна, чтобы изолировать работу. Основная ветка остается стабильной, а изменения развиваются отдельно до момента проверки и merge.

## Merge

Merge объединяет историю двух веток. Если основная ветка не уходила вперед, Git может сделать fast-forward: просто передвинуть указатель. Для учебной практики полезно увидеть настоящий merge commit, поэтому используется:

```bash
git switch main
git merge --no-ff feature/git-notes -m "merge git notes"
```

`--no-ff` просит Git создать merge commit даже тогда, когда fast-forward возможен. Merge commit имеет двух родителей: состояние основной ветки до merge и вершину feature-ветки.

## Конфликты

Конфликт возникает, когда Git не может автоматически совместить изменения. Например, две ветки изменили одну и ту же строку. В этом случае `git status` покажет конфликтующие файлы, а внутри файла будут маркеры:

```text
<<<<<<< HEAD
текущая версия
=======
версия из другой ветки
>>>>>>> feature
```

Нужно вручную выбрать итоговый текст, удалить маркеры, выполнить `git add` и завершить merge через `git commit` или `git merge --continue`.

## Review workflow

Обычный рабочий цикл:

```bash
git status
git switch -c feature/small-change
# изменить файлы
git diff
git add <files>
git diff --cached
git commit -m "describe change"
git switch main
git merge --no-ff feature/small-change -m "merge small change"
git status
```

В реальном проекте вместо локального merge часто создают Pull Request. Но смысл тот же: изменения изолированы в ветке, проверены, обсуждены и только потом попадают в основную линию.

## Что важно запомнить

Branch — это указатель на commit, а не копия проекта. Merge объединяет линии истории. Review workflow нужен не для бюрократии, а для управляемой поставки: маленькая ветка, понятные commit, проверка, затем объединение.
