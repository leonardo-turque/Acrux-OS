#!/usr/bin/env sh
set -eu

FORCE=false
if [ "${1:-}" = "--force" ]; then
  FORCE=true
elif [ "${1:-}" != "" ]; then
  echo "Uso: $0 [--force]" >&2
  exit 2
fi

cd "$(dirname "$0")/.."

env_app_env="${APP_ENV:-}"
if [ -z "$env_app_env" ] && [ -f .env ]; then
  env_app_env="$(awk -F= '/^[[:space:]]*APP_ENV[[:space:]]*=/{print $2; exit}' .env | tr -d '[:space:]' || true)"
fi

if [ "$env_app_env" = "production" ]; then
  echo "Reset bloqueado: APP_ENV=production." >&2
  echo "Este script nao deve ser usado no deploy nem em producao." >&2
  exit 1
fi

if command -v docker >/dev/null 2>&1; then
  ENGINE=docker
elif command -v podman >/dev/null 2>&1; then
  ENGINE=podman
else
  echo "docker ou podman não encontrado." >&2
  exit 1
fi

COMPOSE=""
if [ "$ENGINE" = "docker" ] && docker compose version >/dev/null 2>&1; then
  COMPOSE="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then
  COMPOSE="docker-compose"
elif [ "$ENGINE" = "podman" ] && podman compose version >/dev/null 2>&1; then
  COMPOSE="podman compose"
elif command -v podman-compose >/dev/null 2>&1; then
  COMPOSE="podman-compose"
fi

PROJECT_PREFIXES="acrux-os acrux_os acruxos"
BASE_VOLUMES="acrux_os_postgres_data acrux_os_secrets acrux_os_uploads"

volume_exists() {
  "$ENGINE" volume inspect "$1" >/dev/null 2>&1
}

add_volume() {
  name="$1"
  for existing in $VOLUMES; do
    if [ "$existing" = "$name" ]; then
      return
    fi
  done
  VOLUMES="$VOLUMES $name"
}

VOLUMES=""
for base in $BASE_VOLUMES; do
  if volume_exists "$base"; then
    add_volume "$base"
  fi
  for prefix in $PROJECT_PREFIXES; do
    candidate="${prefix}_${base}"
    if volume_exists "$candidate"; then
      add_volume "$candidate"
    fi
  done
done

echo "Reset destrutivo do banco do Acrux OS."
echo ""
echo "Este comando irá parar a stack e remover somente volumes reconhecidos do projeto:"
if [ -z "$VOLUMES" ]; then
  echo "  nenhum volume existente encontrado"
else
  for volume in $VOLUMES; do
    echo "  - $volume"
  done
fi
echo ""
echo "Dados apagados: PostgreSQL, secrets persistidos da stack e uploads ligados aos dados antigos."
echo "Não será executado volume prune nem remoção genérica."
echo ""

if [ "$FORCE" != "true" ]; then
  expected="RESET ACRUX"
  printf "Digite %s para confirmar: " "$expected"
  read answer
  if [ "$answer" != "$expected" ]; then
    echo "Reset cancelado."
    exit 0
  fi
fi

if [ -n "$COMPOSE" ]; then
  echo "Parando stack com: $COMPOSE down"
  $COMPOSE down --remove-orphans
else
  echo "Compose não encontrado; parando containers conhecidos."
  for container in acrux_os_frontend acrux_os_backend acrux_os_facial acrux_os_facial_service acrux_os_postgres acrux_os_secrets_init; do
    if "$ENGINE" container inspect "$container" >/dev/null 2>&1; then
      "$ENGINE" rm -f "$container" >/dev/null
    fi
  done
fi

for volume in $VOLUMES; do
  echo "Removendo volume $volume"
  "$ENGINE" volume rm "$volume" >/dev/null
done

echo ""
echo "Reset concluído."
echo "Para recriar banco, secrets e schema do zero, execute:"
if [ -n "$COMPOSE" ]; then
  echo "  $COMPOSE up -d --build"
else
  echo "  docker compose up -d --build"
fi
