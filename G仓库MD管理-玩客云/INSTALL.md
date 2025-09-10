# 安装和部署指南

## 方法一：本地开发环境部署

### 1. 安装必要工具

#### 安装 Go
1. 访问 https://golang.org/dl/
2. 下载 Go 1.21+ for Windows
3. 运行安装程序
4. 重启命令行验证：`go version`

#### 安装 CF CLI
1. 访问 https://docs.cloudfoundry.org/cf-cli/install-go-cli.html
2. 下载 CF CLI for Windows
3. 运行安装程序
4. 验证：`cf --version`

### 2. 部署步骤

```powershell
# 1. 初始化 Go 模块
go mod tidy

# 2. 本地测试（可选）
go run .

# 3. 登录 Cloud Foundry
cf login -a https://api.cf.us10-001.hana.ondemand.com -u your_email@example.com
# 输入密码: your_password

# 4. 选择组织和空间
cf target -o "7264758ctrial" -s "dev"

# 5. 部署应用
cf push shy
```

## 方法二：直接使用预编译版本

如果不想安装Go，可以使用以下方法：

### 1. 创建简化的部署包

我已经为你准备了所有必要的文件。你只需要：

1. 确保所有文件都在同一个目录下
2. 安装 CF CLI
3. 运行部署命令

### 2. 部署命令

```powershell
# 登录 Cloud Foundry
cf login -a https://api.cf.us10-001.hana.ondemand.com -u your_email@example.com

# 选择组织和空间  
cf target -o "7264758ctrial" -s "dev"

# 直接推送（Cloud Foundry 会自动编译）
cf push shy
```

## 验证部署

部署成功后：

1. 访问：https://shy.cfapps.us10-001.hana.ondemand.com
2. 点击 "使用 GitHub 登录"
3. 授权后即可使用

## 故障排除

### 如果部署失败：

1. **检查应用状态**：
   ```bash
   cf app shy
   ```

2. **查看日志**：
   ```bash
   cf logs shy --recent
   ```

3. **重新启动**：
   ```bash
   cf restart shy
   ```

### 如果 GitHub 登录失败：

确认 OAuth 应用设置：
- Client ID: `Ov23liP3oA2gJe7c6WFx`
- 回调 URL: `https://shy.cfapps.us10-001.hana.ondemand.com/auth/callback`

## 下一步

部署成功后，你可以：

1. 使用 GitHub 账号登录
2. 选择要管理的仓库
3. 开始编辑 Markdown 文件
4. 保存会自动推送到你的 GitHub 仓库