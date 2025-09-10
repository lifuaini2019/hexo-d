# 安装与部署指南（CF 容器）

本文介绍如何在本地开发与部署到 Cloud Foundry（CF）。已全面中文化，并移除敏感信息，请使用环境变量配置凭据。

一、准备工作
- 安装 Go 1.21+（用于本地运行调试，可选）
- 安装 CF CLI（必须）：https://docs.cloudfoundry.org/cf-cli/
- 创建 GitHub OAuth 应用（见 OAUTH_SETUP.md）

二、本地开发（可选）
1) 安装依赖
- go mod tidy

2) 运行
- PORT=8080 GITHUB_CLIENT_ID=your_client_id GITHUB_CLIENT_SECRET=your_client_secret GITHUB_REDIRECT_URI=http://localhost:8080/auth/callback go run .

3) 访问
- http://localhost:8080

三、部署到 Cloud Foundry
1) 登录与目标空间
- cf login -a <CF_API_ENDPOINT> -u <USERNAME>
- cf target -o <ORG> -s <SPACE>

2) 设置环境变量（两种方式）
- 方式 A：使用命令
  - cf set-env <APP_NAME> GITHUB_CLIENT_ID your_client_id
  - cf set-env <APP_NAME> GITHUB_CLIENT_SECRET your_client_secret
  - cf set-env <APP_NAME> GITHUB_REDIRECT_URI https://your-app.example.com/auth/callback
- 方式 B：在 manifest.yml 中声明变量（注意不要提交真实密钥到仓库）

3) 推送应用
- cf push <APP_NAME>

四、验证部署
- 打开浏览器访问 CF 分配的域名
- 点击“使用 GitHub 登录”，完成授权后进入管理界面

五、故障排除
- 查看应用状态：cf app <APP_NAME>
- 查看最近日志：cf logs <APP_NAME> --recent
- 重启应用：cf restart <APP_NAME>
- 登录失败：检查 OAuth 应用设置与回调 URL
- 文件操作失败：确认仓库权限、分支与路径；检查 GitHub 限流

六、后续操作
- 管理多仓库/多分支
- 新建/编辑/删除 Markdown
- 已修复：文件删除后不存在时返回 404，避免误报