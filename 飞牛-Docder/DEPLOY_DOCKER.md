# 飞牛OS 上的 Docker 部署（本地一键、全自动远程）

本方案在你的“本机”执行脚本，自动登录飞牛OS（your_flyniu_ip），上传部署包，远程安装/检测 Docker 与 Compose，构建并启动容器，并回显状态与日志。已内置随机占位的 GitHub OAuth 凭据（可后续替换为真实值）。

一、前置条件（在你的电脑）
- 已安装：sshpass、ssh、scp、tar
- 可选：预先导出真实 OAuth（否则脚本会自动生成随机占位）
  - export GITHUB_CLIENT_ID=your_client_id
  - export GITHUB_CLIENT_SECRET=your_client_secret
  - export GITHUB_REDIRECT_URI=http://your_flyniu_ip:6201/auth/callback

二、一键执行（在你的电脑）
- cd 飞牛-Docder
- bash ./deploy_flyniu.sh

脚本会自动：
1) 打包当前目录并上传到飞牛OS设备
2) 远程检测/安装 Docker 与 Compose
3) 以环境变量注入 OAuth 到 docker compose
4) 构建镜像并启动容器（端口映射 6201:6201）
5) 回显容器状态和最近 30 行日志

三、部署完成后
- 浏览器访问：http://your_flyniu_ip:6201
- 点击“使用 GitHub 登录”，按需完成授权（用随机占位时无法真实读写，仅验证流程）
- 若要启用真实 GitHub 读写：
  - 在你的电脑上执行：
    - export GITHUB_CLIENT_ID=真实ID
    - export GITHUB_CLIENT_SECRET=真实密钥
    - export GITHUB_REDIRECT_URI=http://your_flyniu_ip:6201/auth/callback
  - 重新执行：bash ./deploy_flyniu.sh

四、手动模式（可选）
1) 打包并上传（在你的电脑）
   - tar czf flyniu_pkg.tgz -C 飞牛-Docder .
   - scp flyniu_pkg.tgz your_username@your_flyniu_ip:/home/your_username/
2) 远端安装与启动（在设备）
   - ssh your_username@your_flyniu_ip
   - mkdir -p ~/hexo-cms-flyniu && mv ~/flyniu_pkg.tgz ~/hexo-cms-flyniu && cd ~/hexo-cms-flyniu
   - tar xzf flyniu_pkg.tgz --strip-components=1
   - 如未安装 Docker：curl -fsSL https://get.docker.com | sh
   - 如未安装 Compose：参考 deploy_flyniu.sh 的安装段
   - GITHUB_CLIENT_ID=your_client_id GITHUB_CLIENT_SECRET=your_client_secret GITHUB_REDIRECT_URI=http://your_flyniu_ip:6201/auth/callback docker compose up -d --build

五、排错
- 查看容器：ssh your_username@your_flyniu_ip 'docker ps'
- 查看日志：ssh your_username@your_flyniu_ip 'docker logs -f hexo-cms-flyniu'
- 端口占用：编辑 docker-compose.yml 改为 "6202:6201" 再执行脚本
- 架构差异：若设备是 ARMv7，需将 Dockerfile 的 GOARCH 改为 arm 并确认内核支持