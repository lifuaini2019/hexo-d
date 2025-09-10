# 🚀 快速开始指南

## 选择测试方式

### 方式1：前端演示（立即可用）
直接双击打开 `test_frontend.html` 文件，可以看到：
- ✅ 完整的用户界面
- ✅ 文件列表和编辑器
- ✅ 模拟的文章内容
- ⚠️ 注意：这只是前端演示，不能真正保存到GitHub

### 方式2：完整功能测试（需要安装Go）

#### 步骤1：安装Go
1. 访问：https://golang.org/dl/
2. 下载 "go1.21.x.windows-amd64.msi"
3. 运行安装程序（默认安装到 C:\Program Files\Go）
4. 重启命令行

#### 步骤2：验证安装
```bash
go version
```
应该显示：`go version go1.21.x windows/amd64`

#### 步骤3：运行本地服务器
```bash
# 初始化依赖
go mod tidy

# 启动服务器
go run .
```

#### 步骤4：访问应用
打开浏览器访问：http://localhost:8080

## 🎯 测试功能

### 前端演示版本可以测试：
- ✅ 界面布局和设计
- ✅ 文件选择和切换
- ✅ 编辑器功能
- ✅ 新建文章流程

### 完整版本可以测试：
- ✅ GitHub OAuth 登录
- ✅ 真实的仓库列表
- ✅ 实际的文件读写
- ✅ 保存到GitHub功能

## 🔧 本地测试配置

如果要测试GitHub功能，需要：

1. **创建GitHub OAuth应用**（可选，已有配置）
   - 访问：https://github.com/settings/developers
   - 创建新的OAuth App
   - 设置回调URL为：`http://localhost:8080/auth/callback`

2. **修改配置**（如果使用自己的OAuth应用）
   - 编辑 `main.go` 中的 `GitHubClientID` 和 `GitHubClientSecret`
   - 修改 `GitHubRedirectURI` 为本地地址

## 📋 测试清单

### 界面测试
- [ ] 登录页面显示正常
- [ ] 管理界面布局正确
- [ ] 响应式设计工作正常

### 功能测试
- [ ] GitHub登录流程
- [ ] 仓库列表加载
- [ ] 分支选择
- [ ] 文件列表显示
- [ ] 文件内容编辑
- [ ] 保存功能
- [ ] 新建文章
- [ ] 删除文件

## 🚀 部署测试

本地测试通过后，可以部署到Cloud Foundry：

```bash
cf login -a https://api.cf.us10-001.hana.ondemand.com -u your_email@example.com
cf target -o "7264758ctrial" -s "dev"
cf push shy
```

## 💡 建议测试顺序

1. **先看前端演示** → 了解界面和交互
2. **安装Go环境** → 准备完整测试
3. **本地运行测试** → 验证所有功能
4. **部署到云端** → 最终上线测试

---

**现在你想从哪种方式开始测试？**