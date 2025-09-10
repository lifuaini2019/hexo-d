# G仓库MD管理（Hexo CMS）- 多用户 GitHub 博客管理系统

本项目是一个基于 Go 的极简 CMS，支持多 GitHub 用户登录管理各自仓库中的 Markdown 文章，适合 Hexo 博客内容的在线编写与维护。

功能特性
- GitHub OAuth 登录：安全可靠的多用户认证
- 仓库/分支管理：选择任意仓库与分支
- Markdown 在线编辑：读取、创建、更新、删除
- 自定义内容目录：默认 source/_posts，可自定义
- 自动同步：保存即推送到 GitHub
- 权限控制：用户只能操作自己有权限的仓库
- 已修复：删除后“文件不存在”提示统一返回 HTTP 404

部署平台
- Cloud Foundry（本目录即 CF 容器部署版本）
- 另有“G仓库MD管理-玩客云”目录用于玩客云环境

快速上手
1) 环境准备
- Go 1.21+（本地运行可选）
- Cloud Foundry CLI（部署到 CF 必需）
- GitHub OAuth 应用：Client ID/Secret 与回调地址

2) 关键环境变量（请在 CF 或本地设置）
- GITHUB_CLIENT_ID
- GITHUB_CLIENT_SECRET
- GITHUB_REDIRECT_URI（例如：https://your-app.example.com/auth/callback 或 http://localhost:8080/auth/callback）
- PORT（可选，默认 8080）

3) 本地运行（开发调试）
- go mod tidy
- PORT=8080 GITHUB_CLIENT_ID=your_client_id GITHUB_CLIENT_SECRET=your_client_secret GITHUB_REDIRECT_URI=http://localhost:8080/auth/callback go run .
- 浏览器访问 http://localhost:8080

4) 部署到 Cloud Foundry
- cf login -a <CF_API_ENDPOINT> -u <USERNAME>
- cf target -o <ORG> -s <SPACE>
- 在 CF 中设置上述环境变量（或使用 manifest.yml 配置）
- cf push <APP_NAME>

项目结构
- main.go                 后端入口（路由/会话/接口）
- github.go               GitHub API 封装
- go.mod                  模块配置
- manifest.yml            CF 部署清单
- deploy-fixed.sh         一键部署脚本（CF）
- DEPLOY_NOW.md           立即部署指南（中文）
- INSTALL.md              安装与部署（中文）
- OAUTH_SETUP.md          GitHub OAuth 配置（中文）
- QUICK_START.md          快速开始（中文）
- run_offline.md          网络受限环境运行建议（中文）
- templates/              页面模板（login.html、admin.html 等）
- test_frontend.html      前端静态演示页面

安全与合规
- 切勿将真实 Client Secret/账户密码写入仓库
- 使用环境变量或平台密钥管理（如 CF 的 env/vars）
- 全程 HTTPS（生产环境）
- 会话与权限控制仅允许访问自身仓库

常见问题
- 无法拉取/保存文件：确认仓库权限、分支与路径存在；检查网络与 GitHub API 限流
- 登录失败：核对 OAuth 设置与回调 URL 是否一致
- 删除后报错：已统一对“文件不存在”返回 404，如仍异常请查看应用日志

许可证
- MIT

贡献
- 欢迎提交 Issue/PR 改进功能与文档