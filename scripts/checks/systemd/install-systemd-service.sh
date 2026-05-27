#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
tmp_dir="$(mktemp -d)"
service_user="$(id -un)"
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
grep -F "ExecStart=$repo_root/app/bin/csctl --root $repo_root serve --host 10.0.4.115 --port 18080" "$unit_file" >/dev/null
grep -F "Restart=always" "$unit_file" >/dev/null
grep -F "WantedBy=multi-user.target" "$unit_file" >/dev/null
