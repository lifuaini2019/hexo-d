#!/usr/bin/env bash
set -euo pipefail

# 配置信息 - 请根据实际情况修改
FLYNIU_HOST="your_flyniu_ip"  # 飞牛OS设备IP地址
FLYNIU_USER="your_username"   # 飞牛OS用户名
FLYNIU_PASS="your_password"   # 飞牛OS密码
APP_DIR="$HOME/hexo-cms-flyniu"
APP_PORT="6201"

need() { command -v "$1" >/dev/null 2>&1 || { echo "缺少依赖：$1，请先安装"; exit 1; }; }
need sshpass; need ssh; need scp; need tar

rand() { tr -dc 'a-z0-9' </dev/urandom | head -c 12; }
: "${GITHUB_CLIENT_ID:=your_github_client_id}"
: "${GITHUB_CLIENT_SECRET:=your_github_client_secret}"
: "${GITHUB_REDIRECT_URI:=http://${FLYNIU_HOST}:${APP_PORT}/auth/callback}"

echo "[0/6] 使用的 OAuth："
echo "  GITHUB_CLIENT_ID=${GITHUB_CLIENT_ID}"
echo "  GITHUB_CLIENT_SECRET=${GITHUB_CLIENT_SECRET}"
echo "  GITHUB_REDIRECT_URI=${GITHUB_REDIRECT_URI}"

TMPDIR="$(mktemp -d)"
PKG="${TMPDIR}/flyniu_pkg.tgz"
ENVF="${TMPDIR}/.env"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# 生成 .env 文件（compose 自动读取）
cat >"${ENVF}" <<EOF
PORT=${APP_PORT}
GITHUB_CLIENT_ID=${GITHUB_CLIENT_ID}
GITHUB_CLIENT_SECRET=${GITHUB_CLIENT_SECRET}
GITHUB_REDIRECT_URI=${GITHUB_REDIRECT_URI}
EOF

echo "[1/6] 打包项目 -> ${PKG}"
cd "${SCRIPT_DIR}"
# 将 .env 一并打包到根目录
tar --exclude="$(basename "${PKG}")" -czf "${PKG}" -C "${SCRIPT_DIR}" . -C "${TMPDIR}" .env

echo "[2/6] 传输到飞牛OS: ${FLYNIU_HOST}"
sshpass -p "$FLYNIU_PASS" scp -o StrictHostKeyChecking=no "${PKG}" "${FLYNIU_USER}@${FLYNIU_HOST}:/home/${FLYNIU_USER}/flyniu_pkg.tgz"

echo "[3/6] 远程部署（安装/检测 Docker 与 Compose，构建并启动）"
sshpass -p "$FLYNIU_PASS" ssh -o StrictHostKeyChecking=no "${FLYNIU_USER}@${FLYNIU_HOST}" /bin/bash <<'REMOTE_EOF'
set -e
APP_DIR="$HOME/hexo-cms-flyniu"
PKG="$HOME/flyniu_pkg.tgz"
APP_PORT="6201"
SUDO_PASS="your_password"  # 请修改为实际密码

s() { printf '%s\n' "$SUDO_PASS" | sudo -S -- "$@"; }

mkdir -p "${APP_DIR}"
mv -f "${PKG}" "${APP_DIR}/" || true
cd "${APP_DIR}"
tar xzf flyniu_pkg.tgz --strip-components=1 || true

# 安装 Docker
if ! command -v docker >/dev/null 2>&1; then
  echo "安装 Docker..."
  curl -fsSL https://get.docker.com | sh
  s usermod -aG docker "$USER" || true
fi

# 安装 Compose 插件
if ! docker compose version >/dev/null 2>&1; then
  echo "安装 Docker Compose 插件..."
  mkdir -p ~/.docker/cli-plugins
  ARCH="$(uname -m)"
  curl -L "https://github.com/docker/compose/releases/download/v2.27.0/docker-compose-linux-${ARCH}" -o ~/.docker/cli-plugins/docker-compose
  chmod +x ~/.docker/cli-plugins/docker-compose
fi

# 修正 docker.sock 权限（尽力）
if [ -S /var/run/docker.sock ]; then
  s chown root:docker /var/run/docker.sock || true
  s chmod 660 /var/run/docker.sock || true
fi

echo "构建并启动容器..."
if docker info >/dev/null 2>&1; then
  docker compose pull || true
  docker compose build --no-cache
  docker compose up -d
else
  echo "使用 sudo 运行 docker/compose ..."
  s docker compose pull || true
  s docker compose build --no-cache
  s docker compose up -d
fi

echo "容器状态："
(docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}\t{{.Status}}') || (printf '%s\n' "$SUDO_PASS" | sudo -S docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}\t{{.Status}}')
REMOTE_EOF

echo "[4/6] 远程容器状态"
sshpass -p "$FLYNIU_PASS" ssh -o StrictHostKeyChecking=no "${FLYNIU_USER}@${FLYNIU_HOST}" 'docker ps --filter name=hexo-cms-flyniu || printf "%s\n" "your_password" | sudo -S docker ps --filter name=hexo-cms-flyniu'

echo "[5/6] 最近30行日志"
sshpass -p "$FLYNIU_PASS" ssh -o StrictHostKeyChecking=no "${FLYNIU_USER}@${FLYNIU_HOST}" 'docker logs --tail=30 hexo-cms-flyniu || printf "%s\n" "your_password" | sudo -S docker logs --tail=30 hexo-cms-flyniu || true'

echo "[6/6] 完成。访问： http://${FLYNIU_HOST}:${APP_PORT}"
echo "如首次授权失败，可在 GitHub OAuth 应用回调保持为 http://${FLYNIU_HOST}:${APP_PORT}/auth/callback"