# 🚀 立即部署 Hexo CMS

所有文件已准备完毕！现在可以直接部署到 Cloud Foundry。

## ✅ 文件检查完成

已创建的文件：
- ✅ main.go (主程序)
- ✅ github.go (GitHub API)
- ✅ go.mod (Go模块配置)
- ✅ manifest.yml (CF部署配置)
- ✅ templates/login.html (登录页面)
- ✅ templates/admin.html (管理界面)
- ✅ README.md (项目说明)
- ✅ INSTALL.md (安装指南)

## 🎯 立即部署步骤

### 1. 安装 CF CLI (如果还没安装)
下载地址：https://docs.cloudfoundry.org/cf-cli/install-go-cli.html

### 2. 打开命令行，运行以下命令：

```bash
# 登录 Cloud Foundry
cf login -a https://api.cf.us10-001.hana.ondemand.com -u your_email@example.com
```
**密码**: `your_email_password`

```bash
# 选择组织和空间
cf target -o "7264758ctrial" -s "dev"

# 部署应用
cf push shy
```

### 3. 等待部署完成

部署过程大约需要 2-3 分钟，Cloud Foundry 会：
- 自动检测 Go 应用
- 下载依赖
- 编译程序
- 启动服务

### 4. 访问应用

部署成功后访问：**https://shy.cfapps.us10-001.hana.ondemand.com**

## 🔧 GitHub OAuth 配置

应用已配置好 GitHub OAuth：
- **Client ID**: `Ov23liP3oA2gJe7c6WFx`
- **Client Secret**: `2ce61580e9f28f6a46bbcec9433625ea340ff982`
- **回调URL**: `https://shy.cfapps.us10-001.hana.ondemand.com/auth/callback`

## 🎉 使用流程

1. **访问应用** → 点击 "使用 GitHub 登录"
2. **授权应用** → 允许访问你的 GitHub 仓库
3. **选择仓库** → 选择要管理的仓库和分支
4. **设置路径** → 默认 `befe/source`，可自定义
5. **开始使用** → 创建、编辑、保存 Markdown 文件

## 🛠️ 故障排除

如果遇到问题：

```bash
# 查看应用状态
cf app shy

# 查看日志
cf logs shy --recent

# 重启应用
cf restart shy
```

## 📞 需要帮助？

如果部署过程中遇到任何问题，请告诉我具体的错误信息，我会帮你解决！

---

**准备好了吗？现在就开始部署吧！** 🚀