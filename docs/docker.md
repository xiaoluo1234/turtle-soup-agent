# Docker 部署和个人微信接入

在 Windows 的项目根目录打开 PowerShell 7.2 或更高版本。需要 Docker Desktop（Linux amd64 容器）、Go 1.25、Node.js 和 npm、Chrome、tar，及已登录的 Codex CLI。

## 快速切换模型

已部署的旧版本请先运行一次部署脚本更新镜像。双击根目录「配置DeepSeek.cmd」，按提示进行隐藏输入。看到 HTTP 200 且服务健康后再建房。配置保存在 data/compose.env，重新部署或开关局域网会沿用模型。DeepSeek 模式只挂载本机 data/deepseek_key 作为模型凭据，沿用原 Docker 代理配置访问官方接口。密钥无效时验证失败，保留正在运行的服务。可用「切回Codex.cmd」恢复已登录的 Codex。

## 服务管理

    ./scripts/deploy.ps1
    docker compose --env-file data/compose.env ps
    ./scripts/wechat.ps1 -Check

部署脚本在本机交叉编译 Go 程序，校验并解包固定版本的 Linux Codex CLI，使用 Compose 启动游戏和独立 PostgreSQL。重新部署时保留数据库卷、令牌和密码。数据库只在容器网络内可用，游戏只映射本机 127.0.0.1:18765。GET /healthz 只检查进程可达性。-Check 还会验证桥接令牌及依赖，不登录。

首次运行会在忽略目录 data 下生成通信令牌和数据库密码。不要删除或共享这些文件。默认 Codex 模式下，容器只读挂载当前用户 Codex 登录文件，使用内置 OpenAI 后端，不挂载完整配置目录。若登录过期，请在宿主机重新登录，再运行 docker compose --env-file data/compose.env up -d --force-recreate game。脚本支持通过 SOUP_DOCKER_PROXY 指定容器可用代理，默认尝试复用 Windows 的回环代理。请勿把代理凭据写入版本库。

    docker compose --env-file data/compose.env stop
    docker compose --env-file data/compose.env start
    docker compose --env-file data/compose.env logs --tail 40 game

两个容器设置了 unless-stopped。Windows 关机期间不提供服务。更新代码或 puzzles 后重新运行部署脚本。数据卷不是备份。

## Windows PowerShell 5.1 启动微信

如果系统禁止运行 ps1，已部署且装好 Node 20 和微信依赖的电脑可直接运行以下命令，无需更改执行策略。第一次安装依赖用 npm.cmd ci --prefix bridge --ignore-scripts --no-audit --no-fund。

    node .\bridge\start.mjs --direct --room "实际群名"

只验证二维码能否生成时，使用 --probe 替代 --room 及群名。扫码后的操作见下文。

## 接入普通个人微信群

1. 准备测试号和唯一群名，先让测试号加入群。使用能登录网页版的账号。告知玩家，@ 消息会由 Codex 在线处理，消耗本机账号额度。
2. 在项目根目录运行以下命令，按提示输入群名。微信桥接单独运行在 Windows 上，复用本机 Chrome。

       ./scripts/wechat.ps1 -Direct

3. 等待终端出现二维码，使用机器人测试号扫码并在手机上确认。不要分享二维码或会话文件。保持该终端运行。若无二维码，检查 Chrome 路径、网络以及微信网页版可用性。可设置 SOUP_CHROME 指向 Chrome 可执行文件。
   已在本机通过 ./scripts/wechat.ps1 -Probe -Direct 验证能取得二维码。-Probe 仅检查，随后关闭，不展示二维码。-Direct 仅让微信桥接的 Chrome 直连，移除此选项即可沿用系统网络设置，不影响 Codex 代理。桥接会对锁定版本的 Wechaty 适配器调整页面等待条件，等待微信的 Angular 组件就绪。升级依赖后请重新验证。
4. 用另一账号在群里通过选人菜单 @机器人 并发送「开始游戏」，接着 @ 提问、请求提示或发送「我来还原 + 推理」。私聊、未 @ 消息和其他群应无响应。
5. Ctrl+C 停止桥接，游戏数据库仍保留。再次启动可用 ./scripts/wechat.ps1 -Direct -Room '实际群名'。

第三方 Wechaty 网页适配器有登录限制和账号风险。群名、昵称重复可能导致误判。建议仅在受控测试群使用。不要同时启动本机 soup.exe -mode wechat，它会占用相同端口。
