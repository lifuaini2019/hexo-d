# 🚀 快速开始（中文）

一、快速体验方式
1) 前端演示（无需后端）
- 双击 test_frontend.html 打开
- 可体验界面、文件列表、编辑器交互
- 注意：不连接 GitHub，无法真实保存

2) 完整功能（需要 Go）
- 安装 Go 1.21+
- go mod tidy
- PORT=8080 GITHUB_CLIENT_ID=your_client_id GITHUB_CLIENT_SECRET=your_client_secret GITHUB_REDIRECT_URI=http://localhost:8080/auth/callback go run .
- 访问 http://localhost:8080

二、核心能力清单
- GitHub OAuth 登录
- 仓库/分支选择
- 读取/编辑/新建/保存 Markdown
- 删除文件（文件不存在返回 404）

三、本地测试建议
- 首看前端演示，熟悉 UI 与流程
- 然后本地运行后端，联通 GitHub 验证完整链路

四、部署到 Cloud Foundry
- cf login -a <CF_API_ENDPOINT> -u <USERNAME>
- cf target -o <ORG> -s <SPACE>
- 设置 GITHUB_CLIENT_ID/GITHUB_CLIENT_SECRET/GITHUB_REDIRECT_URI
- cf push <APP_NAME>

五、问题排查
- 登录失败：检查 OAuth 回调 URL 与权限范围 repo
- GitHub 读写失败：确认仓库权限、分支与路径；注意 API 限流
- CF 日志：cf logs <APP_NAME> --recent