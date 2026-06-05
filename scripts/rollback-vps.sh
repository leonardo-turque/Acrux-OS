#!/usr/bin/env bash
set -euo pipefail

APP_DIR="${APP_DIR:-/opt/acrux-os}"
TARGET_COMMIT="${1:-}"

log() {
  printf '[rollback] %s\n' "$*"
}

fail() {
  printf '[rollback] ERROR: %s\n' "$*" >&2
  exit 1
}

if [ -z "$TARGET_COMMIT" ]; then
  fail "Usage: APP_DIR=/opt/acrux-os scripts/rollback-vps.sh <commit>"
fi

if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
  COMPOSE=(docker compose)
elif command -v podman >/dev/null 2>&1 && podman compose version >/dev/null 2>&1; then
  COMPOSE=(podman compose)
elif command -v docker-compose >/dev/null 2>&1; then
  COMPOSE=(docker-compose)
elif command -v podman-compose >/dev/null 2>&1; then
  COMPOSE=(podman-compose)
else
  fail "Docker Compose or Podman Compose was not found"
fi

cd "$APP_DIR"
[ -d .git ] || fail "APP_DIR is not a git repository: $APP_DIR"
[ -f .env ] || fail ".env was not found in $APP_DIR"

backup=".env.backup.rollback.$(date +%Y%m%d-%H%M%S)"
cp .env "$backup"
chmod 600 "$backup" || true
log "Backed up existing .env to $backup"

git fetch --all --tags
git cat-file -e "${TARGET_COMMIT}^{commit}" || fail "Commit not found: $TARGET_COMMIT"
git checkout --detach "$TARGET_COMMIT"

COMPOSE_FILES=(-f docker-compose.yml)
if [ -f docker-compose.build.yml ]; then
  COMPOSE_FILES+=(-f docker-compose.build.yml)
fi

compose() {
  "${COMPOSE[@]}" "${COMPOSE_FILES[@]}" "$@"
}

compose config --quiet
compose up -d --build --remove-orphans
compose ps

log "Rollback applied to $TARGET_COMMIT without removing volumes"
