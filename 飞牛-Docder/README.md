# G仓库MD管理 - 飞牛OS部署教程

## 项目简介

这是一个基于Go语言开发的GitHub仓库Markdown文件管理系统，专为飞牛OS环境优化，支持通过Web界面直接编辑GitHub仓库中的Markdown文件。

## 功能特性

- 🔐 GitHub OAuth登录认证
- 📁 支持多仓库、多分支管理
- 📝 在线编辑Markdown文件
- 🗂️ 树形目录结构浏览
- 🔍 文件搜索功能
- 📱 移动端适配
- 🚀 Docker容器化部署
- 🔒 HTTPS域名支持

## 系统要求

- 飞牛OS系统
- Docker环境
- 外网访问能力（用于GitHub OAuth）
- 域名（推荐使用HTTPS）

## 部署步骤

### 1. 准备GitHub OAuth应用

1. 登录GitHub，进入 Settings > Developer settings > OAuth Apps
2. 点击 "New OAuth App" 创建新应用
3. 填写应用信息：
   - Application name: `G仓库MD管理`
   - Homepage URL: `https://your-domain.com`
   - Authorization callback URL: `https://your-domain.com/auth/callback`
4. 记录生成的 Client ID 和 Client Secret

### 2. 配置环境变量

在飞牛OS中设置以下环境变量：

```bash
export GITHUB_CLIENT_ID="你的GitHub_Client_ID"
export GITHUB_CLIENT_SECRET="你的GitHub_Client_Secret"
export GITHUB_REDIRECT_URI="https://your-domain.com/auth/callback"
```

### 3. 本地构建（开发机器）

在开发机器上执行以下步骤：

```bash
# 1. 进入项目目录
cd 飞牛-Docder

# 2. 给构建脚本执行权限
chmod +x bd.sh

# 3. 执行构建和上传
./bd.sh
```

构建脚本会自动：
- 交叉编译AMD64架构的Go二进制文件
- 构建Docker镜像
- 上传到飞牛OS服务器
- 生成远程部署脚本

### 4. 飞牛OS部署

SSH连接到飞牛OS服务器：

```bash
ssh your_username@your_flyniu_ip
```

执行部署脚本：

```bash
./fn.sh
```

部署脚本会自动：
- 停止并删除旧容器
- 加载新的Docker镜像
- 启动新容器（端口6201）

### 5. 配置反向代理（可选）

如果使用域名访问，需要配置Nginx反向代理：

```nginx
server {
    listen 80;
    server_name your-domain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl;
    server_name your-domain.com;
    
    ssl_certificate /path/to/your/cert.pem;
    ssl_certificate_key /path/to/your/key.pem;
    
    location / {
        proxy_pass http://localhost:6201;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## 使用说明

### 首次登录

1. 访问 `https://your-domain.com` 或 `http://ip:6201`
2. 点击"使用GitHub登录"
3. 授权应用访问GitHub仓库

### 配置仓库

1. 登录后点击"⚙️ 配置路径"
2. 选择要管理的仓库
3. 选择分支（通常是main或master）
4. 设置同步路径（如：source/_posts）
5. 点击"保存配置"

### 文件管理

- **浏览文件**：左侧树形结构浏览文件和目录
- **编辑文件**：点击文件名进入编辑模式
- **新建文章**：点击"📄 新建文章"按钮
- **删除文件**：在编辑模式下点击"🗑️ 删除文章"
- **搜索文件**：使用顶部搜索框快速查找文件

### 移动端使用

- 点击"📁 配置和文章列表"打开侧边栏
- 支持触摸操作和响应式布局
- 所有功能与桌面端保持一致

## 文件结构

```
飞牛-Docder/
├── bd.sh                    # 本地构建脚本
├── src/                     # 源代码目录
│   ├── main.go             # 主程序
│   ├── github.go           # GitHub API客户端
│   └── templates/          # HTML模板
│       └── admin.html      # 管理界面模板
├── Dockerfile.local        # Docker构建文件
└── README.md              # 本文档
```

## 脚本说明

### bd.sh - 本地构建脚本

功能：
- 交叉编译Go程序为Linux AMD64架构
- 构建Docker镜像
- 上传到飞牛OS服务器
- 生成远程部署脚本

使用方法：
```bash
./bd.sh
```

### fn.sh - 远程部署脚本

功能：
- 停止旧容器
- 加载新镜像
- 启动新容器

使用方法：
```bash
./fn.sh
```

## 故障排除

### 1. OAuth认证失败

**问题**：点击GitHub登录后跳转失败
**解决**：
- 检查GitHub OAuth应用的回调URL设置
- 确认环境变量GITHUB_CLIENT_ID和GITHUB_CLIENT_SECRET正确
- 检查域名DNS解析

### 2. 容器启动失败

**问题**：Docker容器无法启动
**解决**：
```bash
# 查看容器日志
docker logs hexo-cms-container

# 检查端口占用
netstat -tlnp | grep 6201

# 重新部署
./fn.sh
```

### 3. 文件加载失败

**问题**：无法加载GitHub仓库文件
**解决**：
- 检查GitHub Token权限
- 确认仓库和分支名称正确
- 检查网络连接

### 4. 证书错误

**问题**：HTTPS证书验证失败
**解决**：
- 使用distroless/static:nonroot基础镜像（已内置CA证书）
- 或手动添加CA证书到容器

## 安全注意事项

1. **GitHub Token安全**：
   - 定期轮换OAuth应用密钥
   - 限制Token权限范围
   - 不要在日志中记录敏感信息

2. **网络安全**：
   - 使用HTTPS加密传输
   - 配置防火墙规则
   - 定期更新系统和Docker

3. **访问控制**：
   - 仅授权可信用户访问
   - 定期审查OAuth授权
   - 监控异常访问行为

## 更新升级

### 更新应用

1. 修改源代码
2. 执行构建脚本：`./bd.sh`
3. SSH到服务器执行：`./fn.sh`

### 更新配置

1. 修改环境变量
2. 重启容器：`docker restart hexo-cms-container`

## 技术支持

- **项目地址**：本地部署版本
- **问题反馈**：通过GitHub Issues
- **技术文档**：参考本README文档

## 版本历史

- **v1.0.0**：基础功能实现
  - GitHub OAuth登录
  - 文件浏览和编辑
  - Docker容器化部署

- **v1.1.0**：功能增强
  - 移动端适配
  - 文件搜索功能
  - 树形目录结构

- **v1.2.0**：稳定性优化
  - 修复删除文件错误提示
  - 优化前端JavaScript
  - 改进错误处理

## 许可证

本项目采用MIT许可证，详见LICENSE文件。

---

**部署完成后，访问 https://hemd.lifu.eu.org/ 开始使用！**