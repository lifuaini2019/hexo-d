#!/usr/bin/env bash
set -euo pipefail

# 本地一键：编译amd64 → 打包含CA证书的镜像 → 保存tar → 上传到远端 ~，并复制到共享目录
IMAGE_TAG="hexo-cms-flyniu:amd64"
PKG_TAR="hexo-md-amd64.tar"

# 远端
FLY_HOST="your_flyniu_ip"
FLY_USER="your_username"
FLY_PASS="your_password"
REMOTE_HOME="/home/${FLY_USER}"
REMOTE_SHARE="/vol2/1000/临时共享"

# 固定项目根为 飞牛-Docder，源码在其 src/ 下（已检测到 go.mod 存在）
PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"
SRC_DIR="${PROJECT_ROOT}/src"

if [ ! -d "${SRC_DIR}" ] || [ ! -f "${SRC_DIR}/go.mod" ]; then
  echo "未找到源码或 go.mod：${SRC_DIR}"
  exit 1
fi

cd "${PROJECT_ROOT}"

# 应用端口固定 6201，域名固定为 HTTPS；使用你提供的 OAuth 凭据
APP_PORT=6201
GITHUB_CLIENT_ID="your_github_client_id"
GITHUB_CLIENT_SECRET="your_github_client_secret"
GITHUB_REDIRECT_URI="https://your-domain.com/auth/callback"
PUBLIC_URL="https://your-domain.com/"

need() { command -v "$1" >/dev/null 2>&1 || { echo "缺少依赖：$1"; exit 1; }; }
need docker; need sshpass; need ssh; need scp

echo "[项目根] $PROJECT_ROOT"
echo "[源码] $SRC_DIR"
echo "[1/4] 在容器内交叉编译 linux/amd64 静态二进制"
rm -rf bin && mkdir -p bin
docker run --rm -v "$PROJECT_ROOT":/work -w /work golang:1.22-alpine sh -c '
  apk add --no-cache git build-base >/dev/null;
  cd src;
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ../bin/hexo-cms .
'
file bin/hexo-cms || true

echo "[2/4] 生成 Dockerfile.local（使用 distroless/static:nonroot，内置CA证书）"
cat > Dockerfile.local <<'EOF'
# 使用 distroless 静态镜像作为最终镜像，内置 CA 证书
FROM gcr.io/distroless/static:nonroot
WORKDIR /app
# 拷入二进制与模板
COPY bin/hexo-cms /app/hexo-cms
COPY src/templates/ /app/templates/
EXPOSE 6201
USER nonroot:nonroot
ENTRYPOINT ["/app/hexo-cms"]
EOF

echo "[3/4] 构建镜像并导出为 tar"
docker build -f Dockerfile.local -t "${IMAGE_TAG}" .
rm -f "${PKG_TAR}"
docker save "${IMAGE_TAG}" -o "${PKG_TAR}"
ls -lh "${PKG_TAR}"

echo "[3.1] 如遇外网受限无法拉取 distroless，可切换到 scratch + 拷贝证书方案（备用）"
echo "备用方案：将 Dockerfile.local 改为两阶段，从 alpine 复制 /etc/ssl/certs/ca-certificates.crt 到 scratch。"

echo "[4/4] 上传到远端 ${FLY_USER}@${FLY_HOST}:${REMOTE_HOME}/${PKG_TAR}"
sshpass -p "${FLY_PASS}" scp -o StrictHostKeyChecking=no "${PKG_TAR}" "${FLY_USER}@${FLY_HOST}:${REMOTE_HOME}/"

echo "[远端准备：复制一份到共享目录，生成/更新 fn.sh]"
sshpass -p "${FLY_PASS}" ssh -o StrictHostKeyChecking=no "${FLY_USER}@${FLY_HOST}" /bin/bash <<'REMOTE_EOF'
set -e
SUDO_PASS="your_password"
s() { printf '%s\n' "$SUDO_PASS" | sudo -S -- "$@"; }
APP_TAR="${HOME}/hexo-md-amd64.tar"
SHARE_TAR="/vol2/1000/临时共享/hexo-md-amd64.tar"

# 共享目录存在则复制一份
if [ -f "$APP_TAR" ]; then
  s cp -f "$APP_TAR" "$SHARE_TAR" || true
fi

# 写入/更新 fn.sh（远端一键部署）
cat > "${HOME}/fn.sh" <<'FN_EOF'
#!/usr/bin/env bash
set -euo pipefail
SUDO_PASS="your_password"
s() { printf '%s\n' "$SUDO_PASS" | sudo -S -- "$@"; }

APP_NAME="hexo-md"
IMAGE_TAG="hexo-cms-flyniu:amd64"
IMG_TAR="${HOME}/hexo-md-amd64.tar"
APP_PORT=6201

# OAuth 与对外访问域名
GITHUB_CLIENT_ID="your_github_client_id"
GITHUB_CLIENT_SECRET="your_github_client_secret"
GITHUB_REDIRECT_URI="https://your-domain.com/auth/callback"
PUBLIC_URL="https://your-domain.com/"

echo "[1/3] 加载镜像：$IMG_TAR"
s docker load -i "$IMG_TAR"

echo "[2/3] 删除旧容器并重建运行(-p 6201:6201)"
s docker rm -f "$APP_NAME" >/dev/null 2>&1 || true
s docker run -d --name "$APP_NAME" -p ${APP_PORT}:${APP_PORT} \
  -e PORT=${APP_PORT} \
  -e GITHUB_CLIENT_ID="$GITHUB_CLIENT_ID" \
  -e GITHUB_CLIENT_SECRET="$GITHUB_CLIENT_SECRET" \
  -e GITHUB_REDIRECT_URI="$GITHUB_REDIRECT_URI" \
  "$IMAGE_TAG"

echo "[3/3] 状态与日志："
s docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}\t{{.Status}}' | sed -n '1,2p' || true
s docker logs --tail=80 "$APP_NAME" || true
echo "访问地址：${PUBLIC_URL}"
FN_EOF

chmod +x "${HOME}/fn.sh"
echo "已生成可执行脚本：~/fn.sh。SSH后运行：./fn.sh"
REMOTE_EOF

echo "完成。下一步："
echo "1) 本地：重新运行本脚本生成新的镜像并上传： ./bd.sh"
echo "2) 远端：SSH 后执行 ./fn.sh，重启容器；再尝试 GitHub 登录"