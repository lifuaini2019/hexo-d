# G仓库MD管理系统

一个基于Go语言开发的GitHub仓库Markdown文件管理系统，支持多平台部署。

## 🚀 功能特性

- **GitHub OAuth认证**: 安全的GitHub账户登录
- **文件管理**: 创建、编辑、删除Markdown文件
- **实时预览**: 支持Markdown实时预览
- **多仓库支持**: 管理多个GitHub仓库
- **分支切换**: 支持不同分支的文件操作
- **响应式设计**: 适配桌面和移动设备

## 📦 部署方式

本项目支持三种部署方式：

### 1. ARM设备部署 (玩客云等)
```bash
cd G仓库MD管理-玩客云
sudo ./install.sh
```

### 2. Cloud Foundry部署
```bash
cd G仓库MD管理-CF容器
cf push
```

### 3. 飞牛OS Docker部署
```bash
cd 飞牛-Docder
./deploy_flyniu.sh
```

## ⚙️ 配置说明

### GitHub OAuth应用设置

1. 访问 [GitHub Developer Settings](https://github.com/settings/developers)
2. 创建新的OAuth应用
3. 设置回调地址：
   - ARM设备: `http://your-domain.com/auth/callback`
   - Cloud Foundry: `https://your-app.cfapps.io/auth/callback`
   - 飞牛OS: `http://your_flyniu_ip:6201/auth/callback`

### 环境变量配置

```bash
export GITHUB_CLIENT_ID="your_github_client_id"
export GITHUB_CLIENT_SECRET="your_github_client_secret"
export GITHUB_REDIRECT_URI="http://your-domain.com/auth/callback"
export PORT="6201"
```

## 🛠️ 开发环境

- Go 1.19+
- GitHub OAuth应用
- 支持的操作系统：Linux (ARM/AMD64), macOS, Windows

## 📋 项目结构

```
├── G仓库MD管理-玩客云/     # ARM设备版本
├── G仓库MD管理-CF容器/     # Cloud Foundry版本
├── 飞牛-Docder/           # Docker版本
├── 开发部署常用测试说明.md  # 部署指南
├── 飞牛服务器详细信息.md    # 服务器规格说明
└── README.md             # 项目说明
```

## 🔧 本地开发

1. 克隆项目
```bash
git clone <repository-url>
cd <project-directory>
```

2. 配置环境变量
```bash
export GITHUB_CLIENT_ID="your_client_id"
export GITHUB_CLIENT_SECRET="your_client_secret"
export GITHUB_REDIRECT_URI="http://localhost:6201/auth/callback"
```

3. 运行项目
```bash
go mod tidy
go run .
```

4. 访问 http://localhost:6201

## 📖 使用说明

1. 访问应用首页
2. 点击"使用GitHub登录"
3. 授权后进入管理界面
4. 选择仓库和分支
5. 创建或编辑Markdown文件

## 🤝 贡献指南

1. Fork 项目
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 📄 许可证

MIT License

## 🆘 支持

如有问题，请创建Issue或联系维护者。