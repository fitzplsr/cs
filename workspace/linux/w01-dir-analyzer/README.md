# W01-T01 Directory analyzer bash script

Создай `analyze.sh`.

Минимальный контракт:

```bash
./analyze.sh <directory>
```

Вывод должен содержать:

```text
files_total: <number>
dirs_total: <number>
largest_file: <relative-path>
extensions: <ext=count,ext=count,...>
```

Проверка:

```bash
./app/bin/csctl check W01-T01 --yes
```
