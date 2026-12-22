#!/usr/bin/env bash
# Настройка swap и установка зависимостей на Ubuntu/Debian.
# Запуск от root: bash deploy/scripts/setup.sh
set -euo pipefail

SWAP_SIZE="${SWAP_SIZE:-2G}"

# deps.sh проверяет ОС и права root.
bash "$(dirname "$0")/deps.sh"

echo "==> swap ($SWAP_SIZE)"
if swapon --show --noheadings | grep -q .; then
  echo "swap exists"
else
  fallocate -l "$SWAP_SIZE" /swapfile
  chmod 600 /swapfile
  mkswap /swapfile
  swapon /swapfile
  grep -q '^/swapfile ' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi
