# 网络受限环境运行建议（中文）

当本地网络无法顺利下载依赖时，可选以下方案：

方案一：配置 Go 直连或国内代理
- Windows（示例）
  - set GOPROXY=direct
  - set GOSUMDB=off
  - 或使用国内代理：
    - set GOPROXY=https://goproxy.cn,direct
    - set GOSUMDB=sum.golang.google.cn
- 拉取依赖与运行
  - go mod tidy
  - go run .

方案二：仅看前端演示
- 直接双击 test_frontend.html 预览 UI 与交互
- 不涉及 GitHub 实际读写

方案三：直接部署到 Cloud Foundry
- cf login -a <CF_API_ENDPOINT> -u <USERNAME>
- cf target -o <ORG> -s <SPACE>
- 配置 GITHUB_CLIENT_ID/GITHUB_CLIENT_SECRET/GITHUB_REDIRECT_URI
- cf push <APP_NAME>

当前状态检查（示例）
- Go 已安装：go version
- 依赖下载：go mod tidy
- 若仍失败，建议优先使用 CF 部署，或更换网络环境