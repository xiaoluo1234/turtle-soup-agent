# 海龟汤主持人

Go 1.25 + Eino Graph + 可选 PostgreSQL + Wechaty 实验桥接。单实例，支持 H5 房间和三道题轮换。以下命令在项目根目录的 PowerShell 7 运行。

[架构与消息流程](docs/architecture.md) · [开发与回归](docs/development.md) · [任务清单](TODO.md)

## H5 多人游戏

[公网联机与 Render 免费部署](docs/render.md) · [一键部署](https://render.com/deploy?repo=https://github.com/xiaoluo1234/turtle-soup-agent)

部署后打开 http://127.0.0.1:18765/ 。选择昵称建房，或用房间号加入。无需微信扫码。在同一可信 Wi-Fi 下，先双击「开启联机.cmd」，在自动打开的网页建房，点「邀请好友」扫码或复制链接。玩完双击「关闭联机.cmd」。切换模式会结束旧房间。双击「查看日志.cmd」可按排查编号追踪判题。

[联机说明、隐私与测试](docs/web.md)

## Docker 运行与微信接入

Windows + Docker Desktop 环境请参考 [部署与微信扫码说明](docs/docker.md)。游戏和数据库在 Docker 运行，个人微信桥接在本机运行。部署完成后仅需启动桥接，无须再次运行本机 Go 服务。

    ./scripts/deploy.ps1
    ./scripts/wechat.ps1 -Check
    ./scripts/wechat.ps1 -Direct -Room '海龟汤测试群'

## 切换到 DeepSeek

在已更新镜像的 Windows 电脑上双击「配置DeepSeek.cmd」，在本机隐藏输入框粘贴 [DeepSeek API Key](https://platform.deepseek.com/api_keys)。先用独立容器发一条简短的计费请求，成功后自动重启游戏并保留当前局域网模式。旧房间会结束。模型为 deepseek-v4-flash，关闭深度思考。双击「切回Codex.cmd」可恢复 Codex。

密钥以明文保存在本机 data/deepseek_key，容器只读挂载，Git 和镜像构建均排除该文件。请勿共享 data 目录。切回 Codex 后可手动删除此密钥文件。DeepSeek 会收到谜题、玩家提问和必要历史，API 按实际用量收费。只在可信网络联机。

不使用 Docker 时，可设置 DEEPSEEK_API_KEY 环境变量并运行 .\soup.exe -mode chat -backend deepseek。

## 1. 离线试玩

    go build -o soup.exe ./cmd/server
    .\soup.exe

按行粘贴。Ctrl+C 退出。离线只识别这些样例和固定指令，其他问题会回答无法确定。换题请用 chat 模式。

    A 张三 开始游戏
    A 李四 他是故意杀人吗？
    A 张三 他是灯塔看守人吗？
    A 李四 提示
    A 张三 进度
    A 李四 我来还原 有人发生事故
    A 张三 我来还原 看守人关闭灯塔导航灯，船只失去指引触礁沉没，多人死亡

## 2. 使用本机 Codex CLI

    codex.exe login status
    .\soup.exe -mode chat -backend codex

若未登录，先用 codex login 登录。按第一节格式自由提问。微信、题目分析、HTTP 服务也接受 -backend codex。未指定后端时，设置了 LLM_BASE_URL 就沿用 API，否则使用 Codex。demo 始终离线。

Windows 直接调用 PATH 下的 codex.exe，可能与 npm 的 codex.ps1 版本不同。可用 SOUP_CODEX_BIN 指定绝对路径，用 SOUP_CODEX_MODEL 选择模型。忽略个人 config.toml（包括自定义供应商），使用 CLI 内置 OpenAI 服务和已有登录。无需 API Key。题目、玩家文字及必要历史会交给 OpenAI 处理并使用账号额度。请提前告知玩家。

每次请求在新临时目录运行 codex exec，使用 stdin、只读沙箱、临时会话和 JSON Schema，禁用 shell、应用、插件、记忆和联网搜索。最多同时运行两个进程。网页判题限时 75 秒，分析限时 60 秒。Windows 未设置 HTTPS_PROXY 或 HTTP_PROXY 时，仅复用已启用且为单个回环 IP 加端口的系统代理，可通过 SOUP_NO_SYSTEM_PROXY=1 关闭。连接超时时先核对代理和登录。

### 可选的兼容 API

需要兼容 POST /chat/completions、temperature=0 和 response_format=json_object 的模型。以下为配置示例，按供应商控制台填写可用型号、基础地址和密钥。基础地址保留供应商要求的版本前缀，不含 /chat/completions。示例未做在线验证。

    $env:LLM_BASE_URL='https://api.openai.com/v1'
    $env:LLM_MODEL='gpt-4.1-mini'
    $env:LLM_API_KEY=Read-Host '模型 API Key' -MaskInput
    .\soup.exe -mode chat

沿用上面的输入格式，尝试同义改写、否定、复合提问和错误推演。只有明确以「我来还原」「还原」「提交答案」「我的推理是」开头才计分。其他自然语言按问题处理。提示使用「提示」「给个提示」「我要提示」「给我提示」。开局、进度、提示及相同问题回放无需调用模型。模型失败不更新进度。远程模型会收到汤面、汤底、事实和玩家文字，问答附最近六轮相关对局问答，不发群号和用户 ID。先征得玩家同意。密钥只在当前终端进程树使用，结束后关闭终端。

本机兼容服务可用 http://127.0.0.1:端口/v1，除本机外仅接受 HTTPS。可省略本地服务不需要的 Key。远程 API 费用按供应商计费。

## 3. 普通个人微信群（不使用 Docker 时）

第三方网页版方案，受微信账号登录资格、平台规则和浏览器兼容性影响，可能无法登录、掉线或限制账号。依赖含旧版 Puppeteer，建议只在隔离环境使用测试号。不要分享二维码、会话文件或日志。腾讯 openclaw-weixin 2.4.10 的 channel 声明仅 direct，本项目未用它接群聊。

准备 Node 20、Chrome、唯一名称的测试群、唯一群昵称的机器人账号，先让账号加入群。确认 Codex 已登录。首次安装或更新依赖执行前两行。本机已安装并检查过。

    npm ci --prefix bridge --ignore-scripts --no-audit --no-fund
    node bridge/bot.mjs --check
    $env:SOUP_ROOM='海龟汤测试群'
    .\soup.exe -mode wechat -backend codex

若 Chrome 在其他路径，设置 SOUP_CHROME 为浏览器程序绝对路径。检查命令只加载依赖并检查路径，不启动浏览器。桥接启动前会从本地已锁版本的网页版适配器移除关闭 Chrome 沙箱的参数。微信模式自动生成临时令牌并启动 Node 子进程，未向该进程传递模型 Key 或数据库连接配置。服务仅监听 127.0.0.1:18765。保持终端运行，按提示用机器人账号扫码，Ctrl+C 结束。登录受限时停止，先用 chat 模式。

测试群内用微信选人菜单 @机器人，依次发送「开始游戏」「他是故意杀人吗？」「提示」「我来还原 ……」。请另一位玩家交叉提问。普通闲聊、私聊和其他群应无响应。适配器按群名筛选，同名群也能匹配，按昵称推断 @，重名或手输可能误判。微信重登群 ID 可能变化。当前只配置一个群名。未在真实微信账号上验收。

## 4. 题库和存储

网页访问 [/admin](https://turtle-soup-agent.onrender.com/admin) 录题、AI 分析、审核、发布与导出。详见 [题库管理](docs/library.md)。以下文件方式适用于命令行。

复制 puzzles/lighthouse.json 修改。Title、Surface、Solution 分别是标题、汤面、汤底。也可以仅将这三个字段存入 data/raw.json，运行下列命令生成草稿，人工核实后启用。

    .\soup.exe -mode analyze -puzzle data/raw.json > draft.json
    .\soup.exe -mode chat -puzzle draft.json

检查事实不能超出原文，Weight 加总为 100，Core 表示必须完整匹配。HintOrder 从 1 开始，按弱到强排列，跳过已发现事实。确认提示不泄题。最终提交独立评分，部分匹配得一半，向下取整。达到 Pass、核心全对、因果完整、无事实矛盾才通关。当前任何明确矛盾均会阻止通关。模型若错误理解语义仍可能误判。

默认内存运行。需要重启恢复时，预先准备独立空 PostgreSQL 库，再通过 Read-Host -MaskInput 设置 SOUP_DATABASE_URL 为该库的连接 URI。chat 和 wechat 自动建 soup_games 和 soup_messages 两张表，存当前局 JSON 快照和去重回复。库内含汤底、用户 ID、问题，需限制访问。每群只保留最新一局快照，修改题目后进行中的局继续使用旧版本。不要多实例共用库。当前无过期清理，桥接发送失败可能丢回复，重复消息不会重发。

## 5. 复验

    go vet ./...
    go test ./...
    ./test-db.ps1
    node --test bridge/forward.test.mjs
    node bridge/smoke.mjs

数据库脚本在本地 Docker 临时启动独立 postgres:17-alpine，回环随机端口免密，仅在可信单用户主机运行，结束自动停止。无 Docker 时普通 go test 跳过数据库项。默认 smoke 使用编译好的 soup.exe、模拟微信事件和本机模拟模型，不访问微信或真实模型。详见 TODO.md。

额外执行 node bridge/smoke.mjs --codex 可用模拟微信群和真实 Codex 运行双人对局，调用三次在线判题，使用登录账号额度。无须扫码，不会向微信群发消息。
