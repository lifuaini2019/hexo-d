# 🚀 立即部署（Cloud Foundry）

所有必需文件已就绪，可直接推送至 Cloud Foundry。文档已中文化并移除敏感信息，请使用环境变量配置密钥。

一、文件清单（应包含）
- main.go、github.go、go.mod
- manifest.yml
- templates/login.html、templates/admin.html 等
- README.md、INSTALL.md、OAUTH_SETUP.md、QUICK_START.md、run_offline.md

二、步骤
1) 安装 CF CLI：https://docs.cloudfoundry.org/cf-cli/
2) 登录与选择空间
- cf login -a <CF_API_ENDPOINT> -u <USERNAME>
- cf target -o <ORG> -s <SPACE>
3) 配置环境变量（任意其一）
- cf set-env <APP_NAME> GITHUB_CLIENT_ID your_client_id
- cf set-env <APP_NAME> GITHUB_CLIENT_SECRET your_client_secret
- cf set-env <APP_NAME> GITHUB_REDIRECT_URI https://your-app.example.com/auth/callback
或在 manifest.yml 中声明（不要提交真实密钥）
4) 推送应用
- cf push <APP_NAME>

三、部署完成后
- 访问 CF 分配的域名
- 点击“使用 GitHub 登录”，完成授权后开始使用

四、故障排除
- 查看状态：cf app <APP_NAME>
- 查看日志：cf logs <APP_NAME> --recent
- 重启应用：cf restart <APP_NAME>
- 登录失败：核对 OAuth 回调 URL 精确一致