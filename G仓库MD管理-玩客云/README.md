# Hexo CMS - 多用户 GitHub 博客管理系统

这是一个基于 Go 的极简 CMS 系统，支持多 GitHub 用户登录，每个用户可以管理自己仓库的 Markdown 文件。

## 功能特性

- 🔐 **GitHub OAuth 登录** - 安全的多用户认证
- 📁 **仓库管理** - 选择任意 GitHub 仓库和分支
- 📝 **Markdown 编辑** - 在线编辑 Markdown 文件
- 🎯 **自定义路径** - 可配置同步目录路径
- 💾 **自动同步** - 保存自动推送到 GitHub
- 🔒 **权限控制** - 用户只能操作自己的仓库

## 部署到 Cloud Foundry

### 前提条件

1. 安装 [CF CLI](https://docs.cloudfoundry.org/cf-cli/install-go-cli.html)
2. 安装 [Go 1.21+](https://golang.org/dl/)
3. 拥有 Cloud Foundry 账号

### 快速部署

1. **克隆项目**
   ```bash
   git clone <this-repo>
   cd hexo-cms
   ```

2. **运行部署脚本**
   ```powershell
   .\deploy.ps1
   ```
   
   或手动部署：
   ```bash
   # 登录 CF
   cf login -a https://api.cf.us10-001.hana.ondemand.com -u your_email@example.com
   
   # 选择组织和空间
   cf target -o "7264758ctrial" -s "dev"
   
   # 初始化依赖
   go mod tidy
   
   # 推送应用
   cf push shy
   ```

3. **访问应用**
   
   部署成功后，访问：https://shy.cfapps.us10-001.hana.ondemand.com

## GitHub OAuth 配置

应用已配置以下 OAuth 设置：

- **Client ID**: `Ov23liP3oA2gJe7c6WFx`
- **Client Secret**: `2ce61580e9f28f6a46bbcec9433625ea340ff982`
- **授权回调 URL**: `https://shy.cfapps.us10-001.hana.ondemand.com/auth/callback`
- **主页 URL**: `https://shy.cfapps.us10-001.hana.ondemand.com`
- **权限范围**: `repo` (仓库操作权限)

## 使用说明

### 1. 登录系统

1. 访问应用首页
2. 点击 "使用 GitHub 登录"
3. 授权应用访问你的 GitHub 仓库

### 2. 选择仓库和配置

1. 在左侧面板选择要管理的仓库
2. 选择目标分支（通常是 main 或 master）
3. 设置同步路径（默认：`befe/source`）

### 3. 管理文章

- **查看文章**: 左侧列表显示所有 Markdown 文件
- **编辑文章**: 点击文件名在右侧编辑器中打开
- **新建文章**: 点击 "新建文章" 按钮
- **保存文章**: 点击 "保存" 按钮自动推送到 GitHub
- **删除文章**: 点击 "删除" 按钮（需确认）

### 4. Hexo 文章格式

新建文章时会自动生成 Hexo 标准的 Front Matter：

```markdown
---
title: 文章标题
date: 2024-01-01 12:00:00
tags: []
categories: []
---

# 文章标题

在这里开始写作...
```

## 项目结构

```
hexo-cms/
├── main.go           # 主程序入口
├── github.go         # GitHub API 封装
├── go.mod           # Go 模块配置
├── manifest.yml     # CF 部署配置
├── deploy.ps1       # 部署脚本
├── templates/       # HTML 模板
│   ├── login.html   # 登录页面
│   └── admin.html   # 管理界面
└── README.md        # 说明文档
```

## 安全特性

- ✅ Client Secret 存储在后端，不暴露给前端
- ✅ 使用 HTTPS 加密通信
- ✅ Session 管理用户状态
- ✅ 权限控制：用户只能操作自己有权限的仓库
- ✅ OAuth 标准认证流程

## 技术栈

- **后端**: Go + Gin 框架
- **前端**: 原生 HTML/CSS/JavaScript
- **认证**: GitHub OAuth 2.0
- **部署**: Cloud Foundry
- **存储**: GitHub 仓库（无需数据库）

## 故障排除

### 1. 部署失败

- 检查 CF CLI 是否正确安装
- 确认登录凭据正确
- 检查网络连接

### 2. GitHub 登录失败

- 确认 OAuth 应用配置正确
- 检查回调 URL 是否匹配
- 确认应用有足够的权限

### 3. 文件操作失败

- 确认用户对目标仓库有写权限
- 检查分支和路径是否存在
- 确认网络连接正常

## 扩展功能

可以考虑添加的功能：

- 📝 Markdown 实时预览
- 🔍 文章搜索功能
- 📂 支持 `_drafts` 草稿目录
- 🔄 Webhook 自动触发 Hexo 构建
- 🎨 自定义主题和样式
- 📊 文章统计和分析

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！