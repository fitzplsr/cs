#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
tmp_dir="$(mktemp -d)"
service_user="$(id -un)"
service_uid="$(id -u)"
service_gid="$(id -g)"
trap 'rm -rf "$tmp_dir"' EXIT

"$repo_root/scripts/install-systemd-service.sh" \
  --root "$repo_root" \
  --unit-dir "$tmp_dir" \
  --service-name cs-progress-test \
  --user "$service_user" \
  --host 10.0.4.115 \
  --port 18080 \
  --skip-build \
  --no-systemctl

unit_file="$tmp_dir/cs-progress-test.service"
test -f "$unit_file"

grep -F "Description=CS Progress Tracker Web UI" "$unit_file" >/dev/null
grep -F "After=network-online.target" "$unit_file" >/dev/null
grep -F "User=$service_user" "$unit_file" >/dev/null
grep -F "WorkingDirectory=$repo_root" "$unit_file" >/dev/null
grep -F "Environment=CS_TRACKER_HOST=10.0.4.115" "$unit_file" >/dev/null
grep -F "Environment=CS_TRACKER_PORT=18080" "$unit_file" >/dev/null
grep -F "Environment=CS_TRACKER_UID=$service_uid" "$unit_file" >/dev/null
grep -F "Environment=CS_TRACKER_GID=$service_gid" "$unit_file" >/dev/null
grep -E "ExecStart=.*docker compose --project-directory $repo_root -f $repo_root/compose.yaml up --build" "$unit_file" >/dev/null
grep -E "ExecStop=.*docker compose --project-directory $repo_root -f $repo_root/compose.yaml down" "$unit_file" >/dev/null
grep -F "Restart=always" "$unit_file" >/dev/null
grep -F "WantedBy=multi-user.target" "$unit_file" >/dev/null

binary_unit_dir="$tmp_dir/binary"
mkdir -p "$binary_unit_dir"

"$repo_root/scripts/install-systemd-service.sh" \
  --mode binary \
  --root "$repo_root" \
  --unit-dir "$binary_unit_dir" \
  --service-name cs-progress-binary-test \
  --user "$service_user" \
  --host 127.0.0.1 \
  --port 18081 \
  --skip-build \
  --no-systemctl

grep -F "ExecStart=$repo_root/app/bin/csctl --root $repo_root serve --host 127.0.0.1 --port 18081" "$binary_unit_dir/cs-progress-binary-test.service" >/dev/null
