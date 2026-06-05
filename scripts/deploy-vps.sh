#!/usr/bin/env bash
set -euo pipefail

APP_DIR="${APP_DIR:-/opt/acrux-os}"
BRANCH="${DEPLOY_BRANCH:-main}"
REMOTE="${DEPLOY_REMOTE:-origin}"
BACKEND_HEALTH_PATH="${BACKEND_HEALTH_PATH:-/ready}"
FRONTEND_HEALTH_PATH="${FRONTEND_HEALTH_PATH:-/health}"
HEALTH_TIMEOUT_SECONDS="${HEALTH_TIMEOUT_SECONDS:-180}"
USE_BUILD_OVERLAY="${DEPLOY_USE_BUILD_OVERLAY:-true}"
SKIP_GIT="${DEPLOY_SKIP_GIT:-false}"

log() {
  printf '[deploy] %s\n' "$*"
}

fail() {
  printf '[deploy] ERROR: %s\n' "$*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || fail "$1 is required but was not found"
}

detect_compose() {
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    ENGINE="docker"
    COMPOSE=(docker compose)
    return
  fi

  if command -v podman >/dev/null 2>&1 && podman compose version >/dev/null 2>&1; then
    ENGINE="podman"
    COMPOSE=(podman compose)
    return
  fi

  if command -v docker-compose >/dev/null 2>&1; then
    ENGINE="docker"
    COMPOSE=(docker-compose)
    return
  fi

  if command -v podman-compose >/dev/null 2>&1; then
    ENGINE="podman"
    COMPOSE=(podman-compose)
    return
  fi

  fail "Docker Compose or Podman Compose was not found"
}

compose() {
  "${COMPOSE[@]}" "${COMPOSE_FILES[@]}" "$@"
}

show_diagnostics() {
  set +e
  log "Compose status:"
  compose ps
  log "Backend logs:"
  compose logs --no-color --tail=120 backend
  log "Frontend logs:"
  compose logs --no-color --tail=80 frontend
  log "Facial logs:"
  compose logs --no-color --tail=80 facial
  set -e
}

wait_for_http() {
  name="$1"
  url="$2"
  deadline=$((SECONDS + HEALTH_TIMEOUT_SECONDS))

  log "Waiting for $name healthcheck at $url"
  until curl -fsS "$url" >/dev/null 2>&1; do
    if [ "$SECONDS" -ge "$deadline" ]; then
      show_diagnostics
      fail "$name healthcheck failed: $url"
    fi
    sleep 5
  done
}

wait_for_backend_container() {
  api_port="$1"
  deadline=$((SECONDS + HEALTH_TIMEOUT_SECONDS))
  log "Waiting for backend container healthcheck"

  until compose exec -T backend wget -qO- "http://127.0.0.1:${api_port}${BACKEND_HEALTH_PATH}" >/dev/null 2>&1; do
    if [ "$SECONDS" -ge "$deadline" ]; then
      show_diagnostics
      fail "backend container healthcheck failed"
    fi
    sleep 5
  done
}

require_command git
require_command curl

[ -d "$APP_DIR" ] || fail "APP_DIR does not exist: $APP_DIR"
cd "$APP_DIR"
if [ "$SKIP_GIT" != "true" ]; then
  [ -d .git ] || fail "APP_DIR is not a git repository: $APP_DIR"
fi

detect_compose
log "Using ${COMPOSE[*]} in $APP_DIR"

env_snapshot=""
cleanup() {
  if [ -n "$env_snapshot" ]; then
    rm -f "$env_snapshot"
  fi
}
trap cleanup EXIT

if [ -f .env ]; then
  env_snapshot="$(mktemp)"
  cp .env "$env_snapshot"
  chmod 600 "$env_snapshot" || true
  backup=".env.backup.$(date +%Y%m%d-%H%M%S)"
  cp .env "$backup"
  chmod 600 "$backup" || true
  log "Backed up existing .env to $backup"
else
  fail ".env was not found in $APP_DIR. Create the production .env before deploying."
fi

if [ "$SKIP_GIT" = "true" ]; then
  log "Skipping git fetch/reset because DEPLOY_SKIP_GIT=true"
else
  log "Fetching $REMOTE/$BRANCH"
  git fetch "$REMOTE" "$BRANCH"

  log "Resetting tracked source files to $REMOTE/$BRANCH"
  git checkout "$BRANCH" 2>/dev/null || git checkout -B "$BRANCH"
  git reset --hard "$REMOTE/$BRANCH"
fi

[ -f .env ] || fail ".env disappeared after git reset; aborting deploy"
if ! cmp -s "$env_snapshot" .env; then
  cp "$env_snapshot" .env
  chmod 600 .env || true
  log "Restored production .env after git reset"
fi

COMPOSE_FILES=(-f docker-compose.yml)
if [ "$USE_BUILD_OVERLAY" = "true" ] && [ -f docker-compose.build.yml ]; then
  COMPOSE_FILES+=(-f docker-compose.build.yml)
  log "Using local build overlay docker-compose.build.yml"
fi

log "Validating compose configuration"
compose config --quiet

if [ "$USE_BUILD_OVERLAY" != "true" ]; then
  log "Pulling published images"
  compose pull --ignore-pull-failures
fi

log "Starting stack without removing volumes"
compose up -d --build --remove-orphans

compose ps

api_port="$(awk -F= '/^API_PORT=/{print $2}' .env | tail -n 1 | tr -d ' "\r' || true)"
api_port="${api_port:-8080}"
wait_for_backend_container "$api_port"

frontend_port="$(awk -F= '/^FRONTEND_HTTP_PORT=/{print $2}' .env | tail -n 1 | tr -d ' "\r' || true)"
frontend_port="${frontend_port:-80}"
wait_for_http "frontend" "http://127.0.0.1:${frontend_port}${FRONTEND_HEALTH_PATH}"

log "Deploy finished successfully"
