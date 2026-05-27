#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

require_command() {
  local name="$1"
  command -v "$name" >/dev/null 2>&1 || fail "missing required command: $name"
  echo "OK: $name -> $(command -v "$name")"
}

require_command bash
require_command git
require_command ssh
require_command curl
require_command make
require_command grep
require_command sed
require_command python3
require_command node
require_command go

if [[ "${CS_TRACKER_DOCKER:-}" == "1" ]]; then
  echo "OK: Docker runtime detected through CS_TRACKER_DOCKER=1"
else
  require_command docker
  docker --version >/dev/null || fail "docker command is installed but not usable"
  docker compose version >/dev/null || fail "Docker Compose plugin is not usable"
  echo "OK: Docker and Docker Compose are usable on host"
fi

git --version
ssh -V 2>&1 | head -n 1
node --version
go version
python3 --version

echo "INFO: GitHub SSH account access is checked from the host with: ssh -T git@github.com"
echo "environment automated check passed"
