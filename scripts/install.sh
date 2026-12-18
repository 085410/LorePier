#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."

case "${1:---build}" in
  --build) check_only=false ;;
  --check) check_only=true ;;
  *) printf 'Usage: %s [--build|--check]\n' "$0" >&2; exit 2 ;;
esac
if (( $# > 1 )); then
  printf 'Usage: %s [--build|--check]\n' "$0" >&2
  exit 2
fi

docker compose version >/dev/null
umask 077

random_setting() {
  local value
  value=$(openssl rand -hex "$2") || return
  printf '%s=%s\n' "$1" "$value"
}

if [[ ! -e .env && ! -L .env ]]; then
  command -v openssl >/dev/null || {
    printf 'OpenSSL is required to initialize deployment secrets.\n' >&2
    exit 1
  }
  temp_env=$(mktemp .env.install.XXXXXX)
  trap 'rm -f -- "$temp_env"' EXIT

  # Record generated values without placing them on another process's command line.
  {
    printf 'FRONTEND_PORT=%s\n' 4680
    printf 'APP_PORT=%s\n' 4681
    printf 'LOREPIER_BIND_IP=%s\n' 127.0.0.1
    random_setting DB_PASSWORD 32
    random_setting REDIS_PASSWORD 32
    random_setting JWT_SECRET 32
    random_setting SYSTEM_AES_KEY 32
    random_setting SYSTEM_SIGNING_KEY 32
    random_setting GRPC_AUTH_TOKEN 32
  } | awk '
    NR == FNR {
      key = $0
      sub(/=.*/, "", key)
      values[key] = $0
      keys[++total] = key
      next
    }
    /^[A-Z][A-Z0-9_]*=/ {
      key = $0
      sub(/=.*/, "", key)
      if (key in values) {
        print values[key]
        delete values[key]
        next
      }
    }
    { print }
    END {
      for (i = 1; i <= total; i++) {
        key = keys[i]
        if (key in values) print values[key]
      }
    }
  ' - .env.example > "$temp_env"
  ln -- "$temp_env" .env
fi

compose=(docker compose --project-name lorepier --env-file .env -f docker-compose.yml)
"${compose[@]}" config --quiet
if "$check_only"; then
  printf 'Validated LorePier Compose configuration.\n'
  exit 0
fi

"${compose[@]}" up --build -d --wait --wait-timeout 180
"${compose[@]}" ps
