# GitHub OAuth 应用设置指南

## 创建新的 GitHub OAuth 应用

### 步骤 1: 访问 GitHub 开发者设置
访问：https://github.com/settings/developers

### 步骤 2: 创建新应用
点击 **"New OAuth App"** 按钮

### 步骤 3: 填写应用信息
```
Application name: Hexo CMS
Homepage URL: https://shy.cfapps.us10-001.hana.ondemand.com
Application description: 多用户 GitHub 博客管理系统
Authorization callback URL: https://shy.cfapps.us10-001.hana.ondemand.com/auth/callback
```

### 步骤 4: 注册应用
点击 **"Register application"**

### 步骤 5: 获取凭据
- **Client ID**: 复制显示的 Client ID
- **Client Secret**: 点击 "Generate a new client secret" 并复制

### 步骤 6: 更新应用配置
将新的 Client ID 和 Client Secret 提供给开发者更新代码

## 重要提醒
- Client Secret 只显示一次，请妥善保存
- 回调 URL 必须完全匹配，包括协议 (https://)
- 应用创建后可以随时修改设置

## 快速链接
- 创建应用: https://github.com/settings/applications/new
- 管理应用: https://github.com/settings/developers