# csctl

`csctl` is the local CLI for `cs-progress-tracker`.

## Docker-first run

Students should normally use the repository root Docker workflow instead of installing Go and Node locally:

```bash
cd ..
make docker-build
make docker-csctl ARGS="init"
make docker-csctl ARGS="module start W00"
make docker-up HOST=0.0.0.0 PORT=8080
```

Run arbitrary CLI commands through the container:

```bash
make docker-csctl ARGS="status"
make docker-csctl ARGS="check W00-T01 --yes"
```

## Build

Local build is mainly for platform development.

```bash
cd app
make setup
make build
```

## First run

```bash
./bin/csctl --root .. init
./bin/csctl --root .. module start W01
./bin/csctl --root .. task list --module W01
./bin/csctl --root .. task show W01-T01
./bin/csctl --root .. task start W01-T01
./bin/csctl --root .. check W01-T01 --yes
./bin/csctl --root .. report week W01
./bin/csctl --root .. serve --port 8080
./bin/csctl --root .. serve --host 10.0.4.115 --port 8080
```

## Git submission

```bash
./bin/csctl --root .. git branch-task W01-T01
./bin/csctl --root .. git commit-progress --message "W01 progress" --yes
./bin/csctl --root .. git submit W01-T01
```

If `gh` is not installed, `git submit` prints manual PR commands.

## Dashboard

```bash
./bin/csctl --root .. serve --port 8080
```

For LAN access:

```bash
./bin/csctl --root .. serve --host 10.0.4.115 --port 8080
```

The Web UI is Russian-language and is built from `app/web` with React, TypeScript and Vite.

## systemd service

From the repository root:

```bash
sudo scripts/install-systemd-service.sh --host 0.0.0.0 --port 8080 --user "$USER"
systemctl status cs-progress-tracker
journalctl -u cs-progress-tracker -f
```

The installer writes `/etc/systemd/system/cs-progress-tracker.service`, runs Docker Compose by default, calls `systemctl daemon-reload` and enables the service with `enable --now`.

For local binary mode:

```bash
sudo scripts/install-systemd-service.sh --mode binary --host 127.0.0.1 --port 8080 --user "$USER"
```

To remove it:

```bash
sudo scripts/install-systemd-service.sh --uninstall
```

## Frontend development

```bash
cd app/web
npm install
npm test
npm run build
```

`make build` runs the frontend build and embeds the generated static assets into the Go binary.
