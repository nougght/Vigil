#!/usr/bin/env bash
# setup готовит проект без запуска, update обновляет и запускает сервисы на VPS.
# LOAD=1 использует Docker-образы. IMAGE_BASE_URL задаёт каталог с образами
set -euo pipefail

cd "$(dirname "$0")/../.."

download_images() (
  local mode=$1 archive tmp
  local base=${IMAGE_BASE_URL:-}
  local pending=()
  for archive in monitoring-core.tar monitoring-alerts.tar; do
    if [[ ! -s "$archive" || "$mode" == refresh ]]; then
      pending+=("$archive")
    fi
  done
  if (( ${#pending[@]} == 0 )); then
    return
  fi
  if [[ -z "$base" ]]; then
    echo "Set IMAGE_BASE_URL or provide local archives: ${pending[*]}" >&2
    exit 1
  fi

  # Сначала скачиваем весь комплект, чтобы сбой второго запроса не заменил первый архив.
  tmp=$(mktemp -d ./.images.XXXXXXXX)
  trap 'rm -f -- "$tmp/monitoring-core.tar" "$tmp/monitoring-alerts.tar"; rmdir "$tmp"' EXIT
  for archive in "${pending[@]}"; do
    curl -fsSL --output "$tmp/$archive" -- "${base%/}/$archive"
    if [[ ! -s "$tmp/$archive" ]]; then
      echo "Empty download: $archive" >&2
      exit 1
    fi
  done
  for archive in "${pending[@]}"; do
    mv -- "$tmp/$archive" "$archive"
  done
)

case "${1:-}" in
  setup)     tasks=(setup) ;;
  deploy|up) tasks=(up PROD=1 BUILD=0) ;;
  update)    tasks=(update PROD=1) ;;
  deploy-full|full) tasks=(deploy:check-env deploy:config deploy:ca update PROD=1) ;;
  install)   exec bash deploy/scripts/deps.sh ;;
  check-env|cert|renew-cert) exec task "deploy:$1" ;;
  download)  download_images refresh; exit 0 ;;
  load)      exec task deploy:load ;;
  *)
    echo "Usage: $0 {setup|deploy|up|update|deploy-full|install|check-env|cert|renew-cert|download|load}" >&2
    exit 1
    ;;
esac

if [[ "${LOAD:-0}" == 1 ]]; then
  # Проверка до скачивания. Для подготовки без запуска сертификат не нужен.
  if [[ "$1" == setup ]]; then
    task deploy:check-env
  else
    task deploy:check-env PROD=1
  fi
  if [[ "$1" == update && -n "${IMAGE_BASE_URL:-}" ]]; then
    download_images refresh
  else
    download_images missing
  fi
fi

exec task "${tasks[@]}"
