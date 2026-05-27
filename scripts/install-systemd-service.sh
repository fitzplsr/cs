#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$script_dir/.." && pwd)"
service_name="cs-progress-tracker"
service_user="${SUDO_USER:-$(id -un)}"
host="0.0.0.0"
port="8080"
unit_dir="/etc/systemd/system"
skip_build=0
no_systemctl=0
uninstall=0

usage() {
  cat <<'USAGE'
Usage:
  scripts/install-systemd-service.sh [options]

Options:
  --root PATH           Course repository root. Default: parent of scripts/.
  --service-name NAME   systemd service name without .service. Default: cs-progress-tracker.
  --user USER           Linux user that runs csctl. Default: SUDO_USER or current user.
  --host HOST           Host passed to csctl serve. Default: 0.0.0.0.
  --port PORT           Port passed to csctl serve. Default: 8080.
  --unit-dir PATH       Unit directory. Default: /etc/systemd/system.
  --skip-build          Do not run make -C app build before installing.
  --no-systemctl        Write/remove the unit file without systemctl calls.
  --uninstall           Stop, disable and remove the unit.
  -h, --help            Show this help.

Examples:
  sudo scripts/install-systemd-service.sh --host 0.0.0.0 --port 8080 --user "$USER"
  sudo scripts/install-systemd-service.sh --uninstall
USAGE
}

fail() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

require_value() {
  local name="$1"
  local value="${2:-}"
  if [[ -z "$value" ]]; then
    fail "$name requires a value"
  fi
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --root)
      require_value "$1" "${2:-}"
      repo_root="$2"
      shift 2
      ;;
    --service-name)
      require_value "$1" "${2:-}"
      service_name="$2"
      shift 2
      ;;
    --user)
      require_value "$1" "${2:-}"
      service_user="$2"
      shift 2
      ;;
    --host)
      require_value "$1" "${2:-}"
      host="$2"
      shift 2
      ;;
    --port)
      require_value "$1" "${2:-}"
      port="$2"
      shift 2
      ;;
    --unit-dir)
      require_value "$1" "${2:-}"
      unit_dir="$2"
      shift 2
      ;;
    --skip-build)
      skip_build=1
      shift
      ;;
    --no-systemctl)
      no_systemctl=1
      shift
      ;;
    --uninstall)
      uninstall=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      fail "unknown option: $1"
      ;;
  esac
done

[[ "$service_name" =~ ^[A-Za-z0-9_.@-]+$ ]] || fail "invalid service name: $service_name"
[[ "$port" =~ ^[0-9]+$ ]] || fail "port must be numeric: $port"
if (( port < 1 || port > 65535 )); then
  fail "port must be between 1 and 65535: $port"
fi

repo_root="$(cd "$repo_root" && pwd)"
unit_dir="$(mkdir -p "$unit_dir" && cd "$unit_dir" && pwd)"
binary="$repo_root/app/bin/csctl"
unit_file="$unit_dir/$service_name.service"

if [[ "$repo_root" =~ [[:space:]] || "$binary" =~ [[:space:]] ]]; then
  fail "repo path contains whitespace; systemd ExecStart escaping is not supported by this installer"
fi

if [[ "$unit_dir" == "/etc/systemd/system" && "$EUID" -ne 0 ]]; then
  fail "run with sudo to write $unit_dir, or pass --unit-dir for testing"
fi

if ! id -u "$service_user" >/dev/null 2>&1; then
  fail "user does not exist: $service_user"
fi

run_build() {
  if [[ "$skip_build" -eq 1 ]]; then
    return
  fi

  if [[ "$EUID" -eq 0 && "$service_user" != "root" ]]; then
    if command -v sudo >/dev/null 2>&1; then
      sudo -H -u "$service_user" make -C "$repo_root/app" build
      return
    fi
    if command -v runuser >/dev/null 2>&1; then
      runuser -u "$service_user" -- make -C "$repo_root/app" build
      return
    fi
    fail "cannot build as $service_user; install sudo/runuser or run make -C app build and pass --skip-build"
  fi

  make -C "$repo_root/app" build
}

write_unit() {
  local tmp_file
  tmp_file="$(mktemp)"
  cat >"$tmp_file" <<UNIT
[Unit]
Description=CS Progress Tracker Web UI
Wants=network-online.target
After=network-online.target

[Service]
Type=simple
User=$service_user
WorkingDirectory=$repo_root
ExecStart=$binary --root $repo_root serve --host $host --port $port
Restart=always
RestartSec=5
Environment=PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

[Install]
WantedBy=multi-user.target
UNIT
  install -m 0644 "$tmp_file" "$unit_file"
  rm -f "$tmp_file"
}

if [[ "$uninstall" -eq 1 ]]; then
  if [[ "$no_systemctl" -eq 0 ]]; then
    systemctl disable --now "$service_name.service" || true
  fi
  rm -f "$unit_file"
  if [[ "$no_systemctl" -eq 0 ]]; then
    systemctl daemon-reload
  fi
  printf 'Removed %s\n' "$unit_file"
  exit 0
fi

run_build
if [[ ! -x "$binary" ]]; then
  fail "binary not found or not executable: $binary"
fi

write_unit

if [[ "$no_systemctl" -eq 0 ]]; then
  systemctl daemon-reload
  systemctl enable --now "$service_name.service"
fi

printf 'Installed %s\n' "$unit_file"
printf 'Service: %s.service\n' "$service_name"
printf 'URL: http://%s:%s\n' "$host" "$port"
