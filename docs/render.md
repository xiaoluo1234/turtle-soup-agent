# 公网联机

[用 Render 部署此仓库](https://render.com/deploy?repo=https://github.com/xiaoluo1234/turtle-soup-agent)

手动创建 Web Service 时用仓库根目录和默认 ./Dockerfile，健康检查路径为 /healthz。Dockerfile.local 只供本机 Compose 使用，依赖本机生成的文件。已有服务直接部署 main 的最新提交即可。

1. 登录 Render，授权 GitHub 访问这个私有仓库。如果链接无法选择私有仓库，在 Render 选 New → Blueprint，选择 turtle-soup-agent 的 main 分支与根目录 render.yaml。
2. 确认是免费 Web Service、单实例、新加坡区域。若要求付费，先停止。填写 DEEPSEEK_API_KEY（建议单独创建，按量计费）与 SOUP_HOST_PASSWORD（至少 12 位的独立随机口令）。只在 Render 私密变量中填写，勿将密钥提交至仓库或聊天。
3. 部署完成后打开服务的 HTTPS 地址，输入昵称和房主口令建房。点「邀请好友」发送完整链接或二维码，不能只发六位号。任何拿到完整邀请链接的人都能加入，不要公开转发。
4. 免费服务可能休眠，冷启动需等待。房间和计数在内存中，重启会丢失。所有房间共享每个运行实例每 UTC 日 200 次提问和还原上限，失败及缓存命中也计数。重启重置计数，该限制不保证费用上限。无需另建数据库。
5. 云端仅提供网页、同源 WSS 和 /healthz。RENDER_EXTERNAL_HOSTNAME 和 PORT 由 Render 提供。更新代码后在控制台手动部署。

## 题库与管理入口

在 Environment 设置 SOUP_ADMIN_PASSWORD 和 SOUP_LIBRARY_URL 后重新部署。前者是独立的管理员密码，至少 12 位，不能与房主口令相同。后者是同区域 PostgreSQL 的 Internal Database URL。不要把这些值放进仓库或发给玩家。部署日志显示 persistent=true 后，打开 /admin 进行录入。管理登录接口返回 503 时，请检查管理员密码。详见[题库说明](library.md)。

本机 Docker 和云端独立运行。云端不需要 Windows、防火墙设置、Codex 登录文件或本机数据库。
