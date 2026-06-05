#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

env_app_env="${APP_ENV:-}"
if [ -z "$env_app_env" ] && [ -f .env ]; then
  env_app_env="$(awk -F= '/^[[:space:]]*APP_ENV[[:space:]]*=/{print $2; exit}' .env | tr -d '[:space:]' || true)"
fi

if [ "$env_app_env" = "production" ]; then
  echo "Reset bloqueado: APP_ENV=production." >&2
  echo "Este script remove volumes e nao deve ser usado no deploy nem em producao." >&2
  exit 1
fi

if [ "${1:-}" != "--yes-i-know-this-deletes-acrux-data" ]; then
  echo "Uso: scripts/reset-acrux.sh --yes-i-know-this-deletes-acrux-data"
  echo "Remove apenas containers e volumes locais nomeados do Acrux OS: banco, uploads, secrets e cache facial."
  exit 2
fi

runtime=""
if command -v podman >/dev/null 2>&1; then
  runtime="podman"
elif command -v docker >/dev/null 2>&1; then
  runtime="docker"
else
  echo "Podman ou Docker não encontrado."
  exit 1
fi

containers="acrux_os_frontend acrux_os_backend acrux_os_facial acrux_os_facial_service acrux_os_postgres acrux_os_secrets_init"
volumes="acrux_os_postgres_data acrux_os_uploads acrux_os_secrets acrux_os_deepface_models acrux_os_deepface_weights"

for container in $containers; do
  if "$runtime" container exists "$container" 2>/dev/null; then
    "$runtime" rm -f "$container" >/dev/null
  fi
done

for volume in $volumes; do
  if "$runtime" volume exists "$volume" 2>/dev/null; then
    "$runtime" volume rm -f "$volume" >/dev/null
  fi
done

echo "Ambiente local do Acrux OS removido. Suba novamente com go run dev.go ou compose."
