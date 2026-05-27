#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"

CS_TRACKER_UID="$(id -u)" \
CS_TRACKER_GID="$(id -g)" \
CS_TRACKER_HOST=127.0.0.1 \
CS_TRACKER_PORT=18080 \
docker compose --project-directory "$repo_root" -f "$repo_root/compose.yaml" config >/dev/null
