# 20-недельный курс CS для школьника 16 лет: C++ → Go → Backend/Highload/ML

## Профиль ученика

- Возраст: 16 лет.
- Уровень программирования: новичок.
- Математика: школьная программа.
- Нагрузка: около 20 часов в неделю.
- Менторство: 2 раза в неделю, желательно через Pull Request.
- Цель: общий фундамент CS + подготовка к будущей стажировке.
- Языковая траектория: сначала основы C++, затем Go.
- Среда: Linux нативно или VM в VirtualBox.
- Методика: гибкий курс с фиксацией знаний в GitHub и Obsidian/Markdown.

## Основной принцип

Курс строится как спираль:

1. Сначала ученик получает рабочую среду, терминал, Git, базовую дисциплину.
2. Затем осваивает C++ как первый серьёзный язык и инструмент понимания памяти, типов, компиляции и алгоритмов.
3. Параллельно постепенно добавляются алгоритмы и прикладная математика.
4. После C++ подключается Go как язык backend-разработки.
5. Затем идут ОС, сети, БД, web, CI/CD, frontend, ML и System Design.
6. Всё связывается сквозным проектом: Learning Tracker / Event Feed Platform.

## Сквозной проект

Название: `learning-tracker-platform`.

Идея: web-приложение для отслеживания учебного прогресса.

Функции к финалу:

- пользователи;
- учебные цели;
- темы;
- задания;
- отметки прогресса;
- лента событий;
- статистика;
- REST API на Go;
- PostgreSQL;
- frontend на React + TypeScript;
- Docker Compose;
- GitHub Actions;
- нагрузочный тест;
- базовая ML-рекомендация следующей темы;
- system design документ.

## Еженедельный ритм

Рекомендуемая неделя на 20 часов:

- 6 ч — программирование и проект;
- 4 ч — алгоритмы и структуры данных;
- 3 ч — математика;
- 3 ч — системы / Linux / сети / БД / web;
- 2 ч — заметки, английский, чтение документации;
- 2 ч — ревью, исправления, контрольная точка.

Менторские встречи:

- Встреча 1: постановка задач, разбор блокеров, короткая теория.
- Встреча 2: Pull Request review, защита результатов, план исправлений.

## Общий Definition of Done для недели

Неделя засчитывается, если:

- есть Pull Request;
- код запускается по README;
- выполнены core-задания;
- автопроверки проходят;
- есть заметки в Markdown/Obsidian;
- ученик может устно объяснить ключевые идеи недели;
- ментор оставил review или approval.

## 20-недельный план

### Неделя 0. Подготовка среды и диагностика

Цели:

- поставить Linux или VM;
- установить Git, compiler toolchain, VS Code/CLion, Docker;
- создать GitHub-репозиторий;
- настроить SSH;
- создать структуру курса и vault.

Практика:

- `git init`, `commit`, `push`;
- простые команды терминала;
- первый README;
- первая заметка `How I learn CS.md`.

Контроль:

- ученик умеет создать файл, закоммитить, запушить;
- умеет открыть терминал и объяснить текущую директорию;
- есть стартовый репозиторий.

### Неделя 1. Linux, терминал, Git

Темы:

- файловая система;
- пути;
- права;
- процессы;
- stdin/stdout/stderr;
- pipes;
- Git working tree/index/commit/branch.

Практика:

- bash-скрипт анализа директории;
- Git branching exercise;
- заметки по Linux и Git.

Контроль:

- восстановить файл через Git;
- объяснить `|`, `>`, `grep`, `find`, `chmod`;
- показать историю commits.

### Неделя 2. C++ basics I

Темы:

- компиляция;
- типы;
- переменные;
- условия;
- циклы;
- функции;
- ввод/вывод;
- массивы;
- строки.

Практика:

- 20–30 маленьких задач;
- консольный калькулятор;
- парсер простых строк.

Контроль:

- написать программу без IDE, собрать через `g++`;
- объяснить ошибку компиляции;
- решить 3 простые задачи.

### Неделя 3. C++ basics II + STL

Темы:

- `vector`;
- `string`;
- `map`;
- `unordered_map`;
- `set`;
- сортировка;
- функции сравнения;
- базовые STL-алгоритмы.

Практика:

- word frequency;
- простая статистика по файлу;
- 10 задач на массивы, строки, map/set.

Контроль:

- объяснить отличие `map` и `unordered_map`;
- написать частотный словарь;
- объяснить сложность.

### Неделя 4. C++ memory model: pointers, references, stack/heap

Темы:

- адреса;
- указатели;
- ссылки;
- stack/heap;
- `new/delete` обзорно;
- RAII как идея;
- memory leaks;
- debugging.

Практика:

- маленький динамический массив;
- эксперимент со stack/heap;
- отладка через debugger;
- sanitizer по возможности.

Контроль:

- объяснить pointer vs reference;
- найти ошибку доступа к памяти;
- показать исправление.

### Неделя 5. Алгоритмы I: сложность, массивы, строки, стек, очередь

Темы:

- Big-O;
- массив;
- строка;
- стек;
- очередь;
- two pointers;
- sliding window;
- prefix sums.

Практика:

- 10–15 задач;
- валидатор скобок;
- поиск подстроки простым методом;
- анализ логов.

Контроль:

- устное объяснение Big-O;
- 4 задачи на время;
- PR с решениями и тестами.

### Неделя 6. Алгоритмы II: сортировки, бинарный поиск, хеш-таблицы

Темы:

- сортировки;
- binary search;
- binary search on answer;
- hash table;
- collisions;
- частотные методы.

Практика:

- реализация нескольких сортировок;
- задачи на бинарный поиск;
- мини-поисковик по markdown-файлам.

Контроль:

- объяснить `O(n log n)`;
- выбрать структуру данных;
- показать тесты edge cases.

### Неделя 7. Алгоритмы III: деревья, графы, BFS/DFS

Темы:

- дерево;
- бинарное дерево;
- heap;
- граф;
- BFS;
- DFS;
- shortest path intro;
- topological sort intro.

Практика:

- обход дерева;
- поиск пути в лабиринте;
- граф зависимостей учебных тем.

Контроль:

- объяснить BFS/DFS;
- найти цикл зависимостей;
- построить порядок изучения тем.

### Неделя 8. Математика I: линейная алгебра для DS

Темы:

- векторы;
- матрицы;
- dot product;
- нормы;
- расстояния;
- матричное умножение;
- геометрический смысл.

Практика:

- NumPy;
- свой matrix multiplication;
- cosine similarity для заметок.

Контроль:

- посчитать маленький пример руками;
- объяснить, почему векторы важны для ML;
- notebook с экспериментами.

### Неделя 9. Математика II: производные, градиент, оптимизация

Темы:

- функция;
- производная;
- частная производная;
- градиент;
- минимум;
- gradient descent.

Практика:

- визуализация функции;
- реализация gradient descent;
- линейная регрессия без scikit-learn.

Контроль:

- объяснить learning rate;
- показать, когда градиентный спуск расходится;
- notebook + отчёт.

### Неделя 10. Математика III: вероятность, статистика, ML baseline

Темы:

- случайная величина;
- распределение;
- матожидание;
- дисперсия;
- условная вероятность;
- Bayes rule;
- выборка;
- train/test split;
- метрики;
- overfitting.

Практика:

- симуляции;
- гистограммы;
- kNN / logistic regression / decision tree;
- сравнение метрик.

Контроль:

- объяснить overfitting;
- сравнить 2 модели;
- написать небольшой отчёт.

### Неделя 11. Компьютерные системы и ОС I

Темы:

- процесс;
- поток;
- виртуальная память;
- syscall;
- file descriptor;
- signal;
- pipe.

Практика:

- C++ программа, читающая файлы;
- мини-shell level 1;
- эксперименты с процессами.

Контроль:

- объяснить process vs thread;
- запустить внешнюю команду из программы;
- продемонстрировать pipe.

### Неделя 12. ОС II: concurrency и performance

Темы:

- thread;
- mutex;
- race condition;
- deadlock;
- cache locality;
- benchmarking.

Практика:

- race condition demo;
- исправление mutex;
- benchmark sequential/random access.

Контроль:

- объяснить race condition;
- показать замеры;
- объяснить, почему случайный доступ медленнее.

### Неделя 13. Сети и HTTP

Темы:

- IP;
- TCP;
- UDP;
- DNS;
- TLS обзорно;
- HTTP;
- REST;
- cookies;
- latency/throughput;
- retries/timeouts;
- idempotency.

Практика:

- `curl`, `dig`, `ping`, `traceroute`;
- TCP echo server;
- HTTP client;
- первый REST API mock.

Контроль:

- объяснить, что происходит при открытии сайта;
- показать HTTP-запрос через curl;
- реализовать простой endpoint.

### Неделя 14. Базы данных I: SQL и проектирование

Темы:

- relational model;
- table/row/column;
- primary key;
- foreign key;
- constraints;
- normalization;
- ERD;
- SQL;
- joins;
- transactions;
- ACID.

Практика:

- PostgreSQL;
- schema для learning tracker;
- migrations;
- seed data;
- 20 SQL-запросов.

Контроль:

- нарисовать ERD;
- написать JOIN;
- объяснить транзакцию;
- показать migrations.

### Неделя 15. Базы данных II: индексы и оптимизация

Темы:

- B-tree;
- composite index;
- selectivity;
- EXPLAIN;
- EXPLAIN ANALYZE;
- pagination;
- N+1;
- connection pool;
- cache intro.

Практика:

- 100k seed events;
- медленный запрос;
- индекс;
- отчёт до/после;
- cursor pagination.

Контроль:

- объяснить, почему индекс не всегда полезен;
- показать query plan;
- исправить N+1.

### Неделя 16. Go I: основы языка

Темы:

- packages;
- functions;
- structs;
- interfaces;
- slices;
- maps;
- errors;
- testing;
- modules.

Практика:

- CLI на Go;
- парсер JSON;
- unit tests;
- маленький HTTP server.

Контроль:

- объяснить Go modules;
- написать test;
- обработать error без panic.

### Неделя 17. Go II: backend API

Темы:

- net/http или Gin/Chi;
- routing;
- middleware;
- context;
- JSON API;
- PostgreSQL driver;
- migrations;
- auth mock;
- logging.

Практика:

- API для learning tracker;
- CRUD goals/tasks/events;
- integration tests;
- Docker Compose с PostgreSQL.

Контроль:

- запустить API;
- пройти тесты;
- объяснить request lifecycle.

### Неделя 18. Frontend + TypeScript

Темы:

- HTML/CSS basics;
- JavaScript basics;
- TypeScript basics;
- React components;
- props/state;
- forms;
- API calls;
- loading/error states.

Практика:

- dashboard;
- список задач;
- создание цели;
- лента событий;
- подключение к Go API.

Контроль:

- frontend работает с backend;
- есть обработка ошибок;
- есть README.

### Неделя 19. CI/CD, Docker, тестирование, наблюдаемость

Темы:

- Docker image;
- container;
- Docker Compose;
- GitHub Actions;
- lint;
- tests;
- build;
- logs;
- metrics intro;
- load testing.

Практика:

- `docker compose up` поднимает весь проект;
- GitHub Actions на PR;
- k6/Locust нагрузочный тест;
- отчёт по latency.

Контроль:

- сломанный тест ломает CI;
- исправление чинит CI;
- проект запускается одной командой.

### Неделя 20. System Design, highload, финальная защита

Темы:

- requirements;
- API design;
- data model;
- read/write patterns;
- load balancer;
- cache;
- queue;
- async processing;
- replication/sharding обзорно;
- consistency/availability;
- rate limiting;
- failure modes;
- observability.

Практика:

- system design doc;
- архитектурная схема;
- bottleneck analysis;
- план масштабирования;
- ML-рекомендация следующей темы;
- финальная защита.

Контроль:

- demo;
- архитектурная схема;
- ERD;
- API docs;
- load test report;
- EXPLAIN ANALYZE report;
- ML notebook;
- known limitations;
- future roadmap.

## Optional 4–8 недель после курса

### Backend/Highload extension

- Redis;
- message queues;
- Kafka/RabbitMQ intro;
- rate limiting;
- observability;
- profiling;
- Go concurrency deeper;
- Kubernetes intro.

### ML/Data Science extension

- pandas deeper;
- feature engineering;
- gradient boosting;
- recommendation systems;
- ML experiment tracking;
- model serving.

### Systems/C++ extension

- modern C++;
- templates;
- smart pointers;
- sockets in C++;
- allocators overview;
- performance profiling.

