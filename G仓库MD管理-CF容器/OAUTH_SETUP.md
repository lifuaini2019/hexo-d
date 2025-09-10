# GitHub OAuth 应用配置（中文）

一、创建 OAuth 应用
1) 访问 https://github.com/settings/developers
2) 点击 “New OAuth App”
3) 填写信息（示例）
- Application name: G仓库MD管理（Hexo CMS）
- Homepage URL: https://your-app.example.com
- Authorization callback URL: https://your-app.example.com/auth/callback
4) 点击 “Register application”
5) 记录 Client ID，并生成 Client Secret（仅显示一次）

二、本地调试回调地址（示例）
- http://localhost:8080/auth/callback

三、应用中如何使用
- 后端读取环境变量：
  - GITHUB_CLIENT_ID
  - GITHUB_CLIENT_SECRET
  - GITHUB_REDIRECT_URI
- 生产环境请在平台侧（如 CF）设置，不要把真实密钥写入仓库

四、注意事项
- 回调 URL 必须精确一致（含 http/https）
- 若修改了域名或路径，需同步更新 GitHub 应用设置
- Client Secret 请妥善保管，建议使用平台密钥管理