#!/bin/bash

# 🚀 修复版本一键部署脚本
# 修复了移动端仓库和分支拉取问题

echo "🚀 G仓库MD管理系统 - 修复版本一键部署"
echo "=========================================="

# 检查必要文件
if [ ! -f "main.go" ]; then
    echo "❌ 错误: 找不到 main.go 文件"
    exit 1
fi

if [ ! -f "github.go" ]; then
    echo "❌ 错误: 找不到 github.go 文件"
    exit 1
fi

if [ ! -f "templates/admin_fixed.html" ]; then
    echo "❌ 错误: 找不到修复后的模板文件"
    exit 1
fi

echo "📋 部署信息:"
echo "   - 应用名称: shy"
echo "   - Cloud Foundry API: https://api.cf.us10-001.hana.ondemand.com"
echo "   - 组织: 7264758ctrial"
echo "   - 空间: dev"
echo ""

# 备份原始模板文件
if [ -f "templates/admin.html" ]; then
    echo "📦 备份原始模板文件..."
    cp templates/admin.html templates/admin_backup.html
fi

# 使用修复后的模板文件
echo "🔧 应用修复后的模板文件..."
cp templates/admin_fixed.html templates/admin.html

# 登录 Cloud Foundry
echo "🔐 登录 Cloud Foundry..."
cf login -a "https://api.cf.us10-001.hana.ondemand.com" -u "your_email@example.com" -p "your_password"

if [ $? -ne 0 ]; then
    echo "❌ Cloud Foundry 登录失败"
    exit 1
fi

# 设置目标组织和空间
echo "🎯 设置目标组织和空间..."
cf target -o "7264758ctrial" -s "dev"

if [ $? -ne 0 ]; then
    echo "❌ 设置目标失败"
    exit 1
fi

# 初始化 Go 模块
echo "📦 初始化 Go 模块..."
if [ ! -f "go.mod" ]; then
    go mod init hexo-cms
fi

go mod tidy

if [ $? -ne 0 ]; then
    echo "❌ Go 模块初始化失败"
    exit 1
fi

# 编译应用
echo "🔨 编译应用..."
go build -o hexo-cms .

if [ $? -ne 0 ]; then
    echo "❌ 编译失败"
    exit 1
fi

# 创建 manifest.yml
echo "📝 创建部署配置..."
cat > manifest.yml << EOF
---
applications:
- name: shy
  memory: 512M
  disk_quota: 1G
  instances: 1
  buildpacks:
  - go_buildpack
  env:
    GOVERSION: go1.23
    GO_INSTALL_PACKAGE_SPEC: .
EOF

# 部署应用
echo "🚀 部署应用到 Cloud Foundry..."
cf push shy

if [ $? -eq 0 ]; then
    echo ""
    echo "🎉 部署成功！"
    echo "=========================================="
    echo "✅ 应用已成功部署并运行"
    echo "🌐 访问地址: https://shy.cfapps.us10-001.hana.ondemand.com"
    echo ""
    echo "🔧 修复内容:"
    echo "   ✅ 移动端仓库选择器独立事件绑定"
    echo "   ✅ 移动端分支选择器独立事件绑定"
    echo "   ✅ 桌面端和移动端配置同步"
    echo "   ✅ 移动端配置面板完全独立"
    echo "   ✅ 修复了ID冲突导致的事件绑定问题"
    echo ""
    echo "📱 移动端测试:"
    echo "   1. 在手机浏览器中访问上述地址"
    echo "   2. 点击 '📁 配置和文章列表' 按钮"
    echo "   3. 点击 '⚙️ 配置路径' 展开配置"
    echo "   4. 现在应该可以正常选择仓库和分支了"
    echo ""
    echo "🖥️ 桌面端功能保持不变，完全正常"
    echo "=========================================="
else
    echo "❌ 部署失败"
    
    # 恢复原始模板文件
    if [ -f "templates/admin_backup.html" ]; then
        echo "🔄 恢复原始模板文件..."
        cp templates/admin_backup.html templates/admin.html
        rm templates/admin_backup.html
    fi
    
    exit 1
fi

# 清理备份文件
if [ -f "templates/admin_backup.html" ]; then
    rm templates/admin_backup.html
fi

echo "✨ 部署完成！请测试移动端仓库和分支选择功能。"