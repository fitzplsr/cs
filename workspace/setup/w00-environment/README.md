# W00-T01 Environment report

Эта задача фиксирует, что учебная среда готова: Linux, GitHub SSH, Docker и Docker Compose работают, а курс запускается через Docker-first flow.

## Что создать

Создай файл `workspace/setup/w00-environment/environment.md`:

```markdown
# Environment report

## OS

- OS:
- Kernel:
- Shell:

## Git and GitHub

- git version:
- GitHub SSH check:

## Docker runtime

- docker version:
- docker compose version:
- Docker hello-world:

## Tools

- make:
- curl:
- gh, если установлен:
- Go и Node: не устанавливаю на хост для старта курса, использую Docker runtime.

## Notes

- Где открыт Web UI:
- Как буду запускать проверки:
- Что нужно исправить в окружении:
```

Создай заметку `vault/04_Knowledge_Base/How I learn CS.md` и коротко опиши, как будешь вести заметки, фиксировать ошибки проверок и сохранять полезные источники.

## Полезные команды

Запускай из корня репозитория:

```bash
git --version
ssh -T git@github.com
docker --version
docker compose version
make docker-csctl ARGS="status"
```

Если Docker еще не проверен:

```bash
docker run --rm hello-world
```

Go и Node на хосте для старта не нужны: `csctl`, backend и Web UI собираются и запускаются через Docker.

## Проверка

```bash
make docker-csctl ARGS="check W00-T01 --yes"
```

Ту же проверку можно запустить из Web UI кнопкой `Запустить проверку`, когда задача W00-T01 выбрана в интерфейсе.
