#!/usr/bin/env bash
set -euo pipefail

root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

init_env() (
  if [[ -L .env ]]; then
    printf '%s\n' 'Use a regular .env file for this development project.' >&2
    exit 1
  fi
  if [[ -f .env ]]; then
    return
  fi

  local tmp
  tmp="$(mktemp "$root/.env.lorepier.XXXXXXXX")"
  trap 'rm -f -- "$tmp"' EXIT
  {
    printf '%s\n' \
      'COMPOSE_PROJECT_NAME=lorepier_dev' \
      'LOREPIER_VERSION=v0.8.3' \
      'FRONTEND_PORT=4680' \
      'APP_PORT=4681' \
      'DB_USER=lorepier_dev' \
      'DB_NAME=lorepier_dev' \
      'NEO4J_USERNAME=neo4j' \
      'LOG_LEVEL=info'
    printf 'DB_PASSWORD=%s\n' "$(openssl rand -hex 24)"
    printf 'REDIS_PASSWORD=%s\n' "$(openssl rand -hex 24)"
    printf 'NEO4J_PASSWORD=%s\n' "$(openssl rand -hex 24)"
    printf 'JWT_SECRET=%s\n' "$(openssl rand -hex 32)"
    printf 'SYSTEM_AES_KEY=%s\n' "$(openssl rand -hex 16)"
    printf 'SYSTEM_SIGNING_KEY=%s\n' "$(openssl rand -hex 32)"
  } > "$tmp"
  if ! ln -- "$tmp" .env; then
    printf '%s\n' 'The .env file changed during initialization.' >&2
    exit 1
  fi
  printf '%s\n' 'Created the private development .env.'
)

compose() {
  COMPOSE_PROFILES= docker compose \
    --project-name lorepier_dev --env-file "$root/.env" --profile neo4j \
    -f docker-compose.yml -f docker-compose.lorepier-dev.yml "$@"
}

case "${1:-help}" in
  init) init_env ;;
  validate) init_env; compose config --quiet ;;
  pull) init_env; compose pull postgres redis neo4j ;;
  build)
    init_env
    if [[ "${LOREPIER_BUILD_NETWORK:-default}" == host ]]; then
      http_proxy="${http_proxy:-${HTTP_PROXY:-}}" \
      https_proxy="${https_proxy:-${HTTPS_PROXY:-}}" \
      no_proxy="${no_proxy:-${NO_PROXY:-}}" \
        compose build --build-arg http_proxy --build-arg https_proxy --build-arg no_proxy \
          --build-arg HTTP_PROXY --build-arg HTTPS_PROXY --build-arg NO_PROXY app frontend docreader
    else
      compose build app frontend docreader
    fi
    ;;
  up)
    if [[ $# -gt 1 && $2 != --pair-lorehelm ]]; then
      printf '%s\n' 'Optional pairing arguments must follow --pair-lorehelm.' >&2
      exit 2
    fi
    init_env
    compose up -d --no-build --pull never --wait --wait-timeout 240 \
      frontend app postgres redis docreader neo4j
    if [[ $# -gt 1 ]]; then
      shift 2
      python3 scripts/pair-lorehelm.py --rag-container "$(compose ps -q app)" "$@"
    fi
    ;;
  ps) compose ps ;;
  logs) shift; compose logs --tail 100 "$@" ;;
  stop) compose stop frontend app postgres redis docreader neo4j ;;
  help|-h|--help)
    printf '%s\n' 'Usage: bash scripts/lorepier-dev.sh {init|validate|pull|build|up|ps|logs|stop}'
    printf '%s\n' 'Optional: up --pair-lorehelm --chat-container NAME --provision-url HTTPS_ORIGIN --public-url WEB_ORIGIN'
    ;;
  *) printf 'Unknown command: %s\n' "$1" >&2; exit 2 ;;
esac
