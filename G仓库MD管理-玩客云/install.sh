#!/bin/bash

# 🚀 G仓库MD管理系统 - ARM7版本一键安装脚本
# 适用于ARM7架构设备

echo "🚀 G仓库MD管理系统 - ARM7版本安装"
echo "=========================================="

# 检查系统架构
ARCH=$(uname -m)
echo "📋 检测到系统架构: $ARCH"

if [[ "$ARCH" != "armv7l" && "$ARCH" != "arm" ]]; then
    echo "⚠️  警告: 当前系统架构为 $ARCH，此脚本专为ARM7设计"
    echo "   如果确定要继续安装，请按 Enter，否则按 Ctrl+C 退出"
    read
fi

# 检查Go环境
echo "🔍 检查Go环境..."
if ! command -v go &> /dev/null; then
    echo "❌ 未检测到Go环境，开始安装Go 1.19..."
    
    # 下载适用于ARM7的Go
    GO_VERSION="1.19.13"
    GO_TARBALL="go${GO_VERSION}.linux-armv6l.tar.gz"
    
    echo "📦 下载Go ${GO_VERSION} for ARM..."
    wget -q "https://golang.org/dl/${GO_TARBALL}" -O "/tmp/${GO_TARBALL}"
    
    if [ $? -ne 0 ]; then
        echo "❌ Go下载失败，请检查网络连接"
        exit 1
    fi
    
    # 安装Go
    echo "🔧 安装Go..."
    sudo rm -rf /usr/local/go
    sudo tar -C /usr/local -xzf "/tmp/${GO_TARBALL}"
    
    # 设置环境变量
    echo "⚙️ 配置Go环境变量..."
    echo 'export PATH=$PATH:/usr/local/go/bin' | sudo tee -a /etc/profile
    echo 'export GOPATH=$HOME/go' | sudo tee -a /etc/profile
    echo 'export GOPROXY=https://goproxy.cn,direct' | sudo tee -a /etc/profile
    
    # 为当前会话设置环境变量
    export PATH=$PATH:/usr/local/go/bin
    export GOPATH=$HOME/go
    export GOPROXY=https://goproxy.cn,direct
    
    # 清理下载文件
    rm "/tmp/${GO_TARBALL}"
    
    echo "✅ Go安装完成"
else
    echo "✅ Go环境已存在: $(go version)"
fi

# 创建应用目录
APP_DIR="/opt/hexo-cms"
echo "📁 创建应用目录: $APP_DIR"
sudo mkdir -p "$APP_DIR"
sudo chown $USER:$USER "$APP_DIR"

# 复制文件到应用目录
echo "📋 复制应用文件..."
cp -r ./* "$APP_DIR/"
cd "$APP_DIR"

# 初始化Go模块
echo "📦 初始化Go模块..."
go mod init hexo-cms
go mod tidy

# 编译应用
echo "🔨 编译应用..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -o hexo-cms .

if [ $? -ne 0 ]; then
    echo "❌ 编译失败"
    exit 1
fi

echo "✅ 编译成功"

# 创建systemd服务文件
echo "⚙️ 创建系统服务..."
sudo tee /etc/systemd/system/hexo-cms.service > /dev/null <<EOF
[Unit]
Description=Hexo CMS for ARM Device
After=network.target

[Service]
Type=simple
User=$USER
WorkingDirectory=$APP_DIR
ExecStart=$APP_DIR/hexo-cms
Restart=always
RestartSec=5
Environment=PORT=6201

[Install]
WantedBy=multi-user.target
EOF

# 重新加载systemd并启动服务
echo "🚀 启动服务..."
sudo systemctl daemon-reload
sudo systemctl enable hexo-cms
sudo systemctl start hexo-cms

# 检查服务状态
sleep 3
if sudo systemctl is-active --quiet hexo-cms; then
    echo "✅ 服务启动成功"
    
    # 获取本机IP
    LOCAL_IP=$(hostname -I | awk '{print $1}')
    
    echo ""
    echo "🎉 安装完成！"
    echo "=========================================="
    echo "✅ 应用已成功安装并运行在端口 6201"
    echo "🌐 本地访问地址: http://localhost:6201"
    echo "🌐 局域网访问地址: http://$LOCAL_IP:6201"
    echo ""
    echo "📋 服务管理命令:"
    echo "   启动服务: sudo systemctl start hexo-cms"
    echo "   停止服务: sudo systemctl stop hexo-cms"
    echo "   重启服务: sudo systemctl restart hexo-cms"
    echo "   查看状态: sudo systemctl status hexo-cms"
    echo "   查看日志: sudo journalctl -u hexo-cms -f"
    echo ""
    echo "⚠️  重要提醒:"
    echo "   1. 请在GitHub OAuth应用设置中添加回调地址:"
    echo "      http://your-domain.com/auth/callback"
    echo "   2. 确保防火墙允许6201端口访问"
    echo "   3. 如需外网访问，请配置路由器端口转发"
    echo ""
    echo "🔧 配置文件位置: $APP_DIR/main.go"
    echo "📁 应用目录: $APP_DIR"
    echo "=========================================="
    
else
    echo "❌ 服务启动失败"
    echo "📋 查看错误日志: sudo journalctl -u hexo-cms -f"
    exit 1
fi