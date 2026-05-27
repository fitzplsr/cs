# W01-T02 Git branching exercise

Создай настоящий локальный Git-репозиторий в `repo/`, сделай feature-ветку, несколько commit и merge обратно в основную ветку.

Минимальная структура после выполнения:

```text
workspace/linux/w01-git-branching/
└── repo/
    ├── .git/
    ├── notes.md
    └── release.md
```

Проверка смотрит на состояние Git-репозитория: наличие ветки `feature/git-notes`, merge commit, tracked-файлы и чистый working tree.

Проверка:

```bash
./app/bin/csctl check W01-T02 --yes
```
