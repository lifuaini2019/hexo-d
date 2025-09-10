#!/usr/bin/env bash
set -euo pipefail

# 本地参数（构建与推送）
IMAGE_NAME="hexo-cms-flyniu:latest"
PKG_IMAGE="hexo-cms-flyniu.tar"
ENV_FILE=".env"

# 远端设备（飞牛OS）
FLYNIU_HOST="your_flyniu_ip"
FLYNIU_USER="your_username"
FLYNIU_PASS="your_password"
REMOTE_DIR="/home/${FLYNIU_USER}"
APP_PORT="6201"

# 可覆盖的 OAuth（未设置时使用当前默认）
: "${GITHUB_CLIENT_ID:=your_github_client_id}"
: "${GITHUB_CLIENT_SECRET:=your_github_client_secret}"
: "${GITHUB_REDIRECT_URI:=http://${FLYNIU_HOST}:${APP_PORT}/auth/callback}"

need() { command -v "$1" >/dev/null 2>&1 || { echo "缺少依赖：$1，请先安装"; exit 1; }; }
need docker; need sshpass; need ssh; need scp

echo "[1/6] 本机构建镜像 ${IMAGE_NAME}"
docker build -t "${IMAGE_NAME}" .

echo "[2/6] 保存镜像为 ${PKG_IMAGE}"
rm -f "${PKG_IMAGE}"
docker save "${IMAGE_NAME}" -o "${PKG_IMAGE}"

echo "[3/6] 生成 .env（供远端 compose 使用）"
cat > "${ENV_FILE}" <<EOF
PORT=${APP_PORT}
GITHUB_CLIENT_ID=${GITHUB_CLIENT_ID}
GITHUB_CLIENT_SECRET=${GITHUB_CLIENT_SECRET}
GITHUB_REDIRECT_URI=${GITHUB_REDIRECT_URI}
EOF

echo "[4/6] 推送镜像与配置到飞牛OS"
sshpass -p "${FLYNIU_PASS}" scp -o StrictHostKeyChecking=no "${PKG_IMAGE}" docker-compose.yml "${ENV_FILE}" "${FLYNIU_USER}@${FLYNIU_HOST}:${REMOTE_DIR}/"

echo "[5/6] 远端加载镜像并启动（非交互 sudo）"
sshpass -p "${FLYNIU_PASS}" ssh -o StrictHostKeyChecking=no "${FLYNIU_USER}@${FLYNIU_HOST}" /bin/bash <<'REMOTE_EOF'
set -e
SUDO_PASS="your_password"
s() { printf '%s\n' "$SUDO_PASS" | sudo -S -- "$@"; }

cd ~
# 加载镜像
s docker load -i "${HOME}/hexo-cms-flyniu.tar"

# 若缺 compose 插件则安装（尽力）
if ! docker compose version >/dev/null 2>&1; then
  echo "安装 Docker Compose 插件（如有必要）..."
  mkdir -p ~/.docker/cli-plugins
  ARCH="$(uname -m)"
  curl -L "https://github.com/docker/compose/releases/download/v2.27.0/docker-compose-linux-${ARCH}" -o ~/.docker/cli-plugins/docker-compose
  chmod +x ~/.docker/cli-plugins/docker-compose
fi

# 使用 env_file 启动（映射端口 6201:6201）
s docker compose -f "${HOME}/docker-compose.yml" --env-file "${HOME}/.env" up -d

echo "容器状态："
(s docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}\t{{.Status}}') || true
REMOTE_EOF

echo "[6/6] 完成。现在访问：http://${FLYNIU_HOST}:${APP_PORT}"
echo "查看日志：ssh ${FLYNIU_USER}@${FLYNIU_HOST} 'printf \"%s\\n\" \"${FLYNIU_PASS}\" | sudo -S docker logs -f hexo-cms-flyniu'">