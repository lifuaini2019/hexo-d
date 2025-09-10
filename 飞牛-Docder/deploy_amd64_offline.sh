#!/usr/bin/env bash
set -euo pipefail

# 固定使用 amd64，避免 exec format error
IMAGE_TAG="hexo-cms-flyniu:amd64"
PKG_TAR="hexo-md-amd64.tar"

# 远端（飞牛OS）
FLY_HOST="your_flyniu_ip"
FLY_USER="your_username"
FLY_PASS="your_password"
REMOTE_DIR="/vol2/1000/临时共享"
REMOTE_LOAD_PATH="${REMOTE_DIR}/${PKG_TAR}"

# 应用端口：内外都用 6201
APP_PORT_IN=6201
APP_PORT_OUT=6201

# OAuth 环境（按你提供的，端口回到 6201）
GITHUB_CLIENT_ID="your_github_client_id"
GITHUB_CLIENT_SECRET="your_github_client_secret"
GITHUB_REDIRECT_URI="http://${FLY_HOST}:${APP_PORT_OUT}/auth/callback"

need() { command -v "$1" >/dev/null 2>&1 || { echo "缺少依赖：$1"; exit 1; }; }
need docker; need sshpass; need ssh; need scp

echo "[1/6] 使用官方 golang 镜像在本机容器内交叉编译 linux/amd64 静态二进制"
# 在容器中编译，避免本机 Go 版本差异；输出到 ./bin/hexo-cms
rm -rf bin && mkdir -p bin
docker run --rm -v "$PWD":/work -w /work golang:1.22-alpine sh -c '
  apk add --no-cache git build-base >/dev/null;
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/hexo-cms ./src
'
file bin/hexo-cms || true

echo "[2/6] 生成极简 Dockerfile.local（scratch 打包，无需外网拉基础镜像）"
cat > Dockerfile.local <<'EOF'
FROM scratch
WORKDIR /app
COPY bin/hexo-cms /app/hexo-cms
COPY src/templates/ /app/templates/
EXPOSE 6201
ENTRYPOINT ["/app/hexo-cms"]
EOF

echo "[3/6] 构建 amd64 镜像并导出为 tar（不访问外网）"
docker build -f Dockerfile.local -t "${IMAGE_TAG}" .
rm -f "${PKG_TAR}"
docker save "${IMAGE_TAG}" -o "${PKG_TAR}"
ls -lh "${PKG_TAR}"

echo "[4/6] 上传 tar 到飞牛共享目录：${REMOTE_DIR}"
sshpass -p "${FLY_PASS}" scp -o StrictHostKeyChecking=no "${PKG_TAR}" "${FLY_USER}@${FLY_HOST}:${REMOTE_DIR}/"

echo "[5/6] 远端仅执行 docker load 与 docker run（映射 ${APP_PORT_OUT}:${APP_PORT_IN}）"
sshpass -p "${FLY_PASS}" ssh -o StrictHostKeyChecking=no "${FLY_USER}@${FLY_HOST}" /bin/bash <<'REMOTE_SH'
set -e
SUDO_PASS="your_password"
s() { printf '%s\n' "$SUDO_PASS" | sudo -S -- "$@"; }

IMG_TAR="/vol2/1000/临时共享/hexo-md-amd64.tar"
APP_NAME="hexo-md"
APP_PORT_IN=6201
APP_PORT_OUT=6201
IMAGE_TAG="hexo-cms-flyniu:amd64"

# 加载镜像
s docker load -i "$IMG_TAR"

# 若已存在则先移除（不影响其它容器）
s docker rm -f "$APP_NAME" >/dev/null 2>&1 || true

# 运行：只映射端口与必要环境，不改任何 Docker 配置
s docker run -d --name "$APP_NAME" -p ${APP_PORT_OUT}:${APP_PORT_IN} \
  -e PORT=${APP_PORT_IN} \
  -e GITHUB_CLIENT_ID="your_github_client_id" \
  -e GITHUB_CLIENT_SECRET="your_github_client_secret" \
  -e GITHUB_REDIRECT_URI="http://your_flyniu_ip:6201/auth/callback" \
  "$IMAGE_TAG"

echo "容器状态："
(s docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}\t{{.Status}}' | sed -n '1,2p') || true
echo "最近日志："
(s docker logs --tail=60 hexo-md) || true
REMOTE_SH

echo "[6/6] 完成。请访问：http://${FLY_HOST}:${APP_PORT_OUT}"
echo "如需查看日志：ssh ${FLY_USER}@${FLY_HOST} \"printf '%s\n' '${FLY_PASS}' | sudo -S docker logs -f hexo-md\""