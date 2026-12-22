#!/usr/bin/env bash
# Установка зависимостей для сборки и деплоя на VPS (Ubuntu/Debian): Docker, Go, Node, Task.
# Запуск от root, повторный запуск ставит только недостающее или обновляет версии:
#   bash deps.sh
#   GO_VERSION=1.27.3 NODE_MAJOR=24 TASK_VERSION=3.54.0 bash deps.sh
set -euo pipefail

GO_VERSION="${GO_VERSION:-1.27.3}"
NODE_MAJOR="${NODE_MAJOR:-24}"
TASK_VERSION="${TASK_VERSION:-3.54.0}"

log() { printf '\n==> %s\n' "$*"; }

[ "$(id -u)" -eq 0 ] || { echo "run with root" >&2; exit 1; }

. /etc/os-release
case "$ID" in
  ubuntu|debian) ;;
  *) echo "unexpected OS: $ID" >&2; exit 1 ;;
esac

arch="$(dpkg --print-architecture)"

log "packages"
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -y -q ca-certificates curl git openssl gnupg
install -m 0755 -d /etc/apt/keyrings

log "Docker"
if command -v docker >/dev/null && docker compose version >/dev/null 2>&1; then
  echo "docker already installed: $(docker --version)"
else
  # официальный apt-репозиторий: https://docs.docker.com/engine/install/
  curl -fsSL "https://download.docker.com/linux/$ID/gpg" -o /etc/apt/keyrings/docker.asc
  chmod a+r /etc/apt/keyrings/docker.asc
  echo "deb [arch=$arch signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/$ID ${VERSION_CODENAME} stable" \
    > /etc/apt/sources.list.d/docker.list
  apt-get update -q
  apt-get install -y -q docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
fi
systemctl enable --now docker

log "Go $GO_VERSION"
if [ -x /usr/local/go/bin/go ] && /usr/local/go/bin/go version | grep -q "go$GO_VERSION "; then
  echo "go already installed"
else
  rm -rf /usr/local/go
  curl -fsSL "https://go.dev/dl/go$GO_VERSION.linux-$arch.tar.gz" | tar -C /usr/local -xz
fi
ln -sf /usr/local/go/bin/go /usr/local/bin/go

log "Node $NODE_MAJOR"
if command -v node >/dev/null && node --version | grep -q "^v$NODE_MAJOR\."; then
  echo "node already installed: $(node --version)"
else
  # официальный apt-репозиторий NodeSource: https://github.com/nodesource/distributions
  curl -fsSL "https://deb.nodesource.com/gpgkey/nodesource-repo.gpg.key" \
    | gpg --dearmor --yes -o /etc/apt/keyrings/nodesource.gpg
  echo "deb [signed-by=/etc/apt/keyrings/nodesource.gpg] https://deb.nodesource.com/node_$NODE_MAJOR.x nodistro main" \
    > /etc/apt/sources.list.d/nodesource.list
  apt-get update -q
  apt-get install -y -q nodejs
fi

log "Task $TASK_VERSION"
if command -v task >/dev/null && task --version | grep -q "$TASK_VERSION"; then
  echo "task already installed"
else
  curl -fsSL "https://github.com/go-task/task/releases/download/v$TASK_VERSION/task_linux_$arch.tar.gz" \
    | tar -C /usr/local/bin -xz task
fi
