#!/bin/bash

# 🚀 G仓库MD管理系统 - ARM设备部署脚本
# 通用ARM设备部署脚本

echo "🚀 G仓库MD管理系统 - ARM设备部署"
echo "=========================================="
echo "📋 部署信息:"
echo "   - 目标设备: ARM架构设备"
echo "   - 本地端口: 6201"
echo "   - GitHub回调: http://your-domain.com/auth/callback"
echo ""

# 检查必要文件
echo "🔍 检查部署文件..."
if [ ! -f "main.go" ]; then
    echo "❌ main.go 文件不存在"
    exit 1
fi

if [ ! -f "install.sh" ]; then
    echo "❌ install.sh 文件不存在"
    exit 1
fi

if [ ! -d "templates" ]; then
    echo "❌ templates 目录不存在"
    exit 1
fi

echo "✅ 所有必要文件检查完成"

# 创建部署包
echo "📦 创建部署包..."
DEPLOY_DIR="hexo-cms-arm-$(date +%Y%m%d_%H%M%S)"
mkdir -p "$DEPLOY_DIR"

# 复制必要文件
cp main.go "$DEPLOY_DIR/"
cp github.go "$DEPLOY_DIR/"
cp go.mod "$DEPLOY_DIR/"
cp install.sh "$DEPLOY_DIR/"
cp -r templates "$DEPLOY_DIR/"

# 创建部署说明
cat > "$DEPLOY_DIR/README.md" << 'EOF'
# G仓库MD管理系统 - ARM设备版本

## 🚀 快速部署

1. 上传整个文件夹到ARM设备
2. 运行安装脚本：
   ```bash
   sudo ./install.sh
   ```

## 🌐 访问地址
- 域名访问: http://your-domain.com
- 本地访问: http://localhost:6201

## ⚙️ GitHub OAuth配置
- 回调地址: http://your-domain.com/auth/callback
- 需要在GitHub OAuth应用中配置此回调地址

## 📋 服务管理
```bash
# 查看服务状态
sudo systemctl status hexo-cms

# 重启服务
sudo systemctl restart hexo-cms

# 查看日志
sudo journalctl -u hexo-cms -f
```

## 🔧 环境变量配置
在main.go中修改以下配置：
- GITHUB_CLIENT_ID: 你的GitHub OAuth应用ID
- GITHUB_CLIENT_SECRET: 你的GitHub OAuth应用密钥
- GITHUB_REDIRECT_URI: 你的回调地址
EOF

# 打包
echo "📦 打包部署文件..."
tar -czf "${DEPLOY_DIR}.tar.gz" "$DEPLOY_DIR"

echo "✅ 部署包创建完成: ${DEPLOY_DIR}.tar.gz"
echo ""
echo "🎯 部署步骤:"
echo "1. 将 ${DEPLOY_DIR}.tar.gz 上传到ARM设备"
echo "2. 在设备上解压: tar -xzf ${DEPLOY_DIR}.tar.gz"
echo "3. 进入目录: cd $DEPLOY_DIR"
echo "4. 运行安装: sudo ./install.sh"
echo "5. 访问测试: http://your-domain.com"
echo ""
echo "🔧 GitHub OAuth配置:"
echo "   回调地址: http://your-domain.com/auth/callback"
echo ""
echo "🎉 准备完成！请上传到ARM设备进行部署测试。"