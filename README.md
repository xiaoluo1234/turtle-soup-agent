# 海龟汤主持人

Go 1.25 + Eino Graph + 可选 PostgreSQL + Wechaty 实验桥接。单实例，一次加载一道题。以下命令在项目根目录的 PowerShell 7 运行。

## 1. 离线试玩

    go build -o soup.exe .
    .\soup.exe

按行粘贴。Ctrl+C 退出。离线只识别这些样例和固定指令，其他问题会回答无法确定。换题请用 chat 模式。

    A 张三 开始游戏
    A 李四 他是故意杀人吗？
    A 张三 他是灯塔看守人吗？
    A 李四 提示
    A 张三 进度
    A 李四 我来还原 有人发生事故
    A 张三 我来还原 看守人关闭灯塔导航灯，船只失去指引触礁沉没，多人死亡

## 2. 真实模型

需要兼容 POST /chat/completions、temperature=0 和 response_format=json_object 的模型。以下为配置示例，按供应商控制台填写可用型号、基础地址和密钥。基础地址保留供应商要求的版本前缀，不含 /chat/completions。示例未做在线验证。

    $env:LLM_BASE_URL='https://api.openai.com/v1'
    $env:LLM_MODEL='gpt-4.1-mini'
    $env:LLM_API_KEY=Read-Host '模型 API Key' -MaskInput
    .\soup.exe -mode chat

沿用上面的输入格式，尝试同义改写、否定、复合提问和错误推演。只有明确以「我来还原」「还原」「提交答案」「我的推理是」开头才计分。其他自然语言按问题处理。提示使用「提示」「给个提示」「我要提示」「给我提示」。开局、进度、提示及相同问题回放无需调用模型。模型失败不更新进度。远程模型会收到汤面、汤底、事实和玩家文字，问答附最近六轮相关对局问答，不发群号和用户 ID。先征得玩家同意。密钥只在当前终端进程树使用，结束后关闭终端。

本机兼容服务可用 http://127.0.0.1:端口/v1，除本机外仅接受 HTTPS。可省略本地服务不需要的 Key。远程 API 费用按供应商计费。

## 3. 普通个人微信群

第三方网页版方案，受微信账号登录资格、平台规则和浏览器兼容性影响，可能无法登录、掉线或限制账号。依赖含旧版 Puppeteer，建议只在隔离环境使用测试号。不要分享二维码、会话文件或日志。腾讯 openclaw-weixin 2.4.10 的 channel 声明仅 direct，本项目未用它接群聊。

准备 Node 20、Chrome、唯一名称的测试群、唯一群昵称的机器人账号，先让账号加入群。在同一终端保留上一步模型配置。首次安装或更新依赖执行前两行。本机已安装并检查过。

    npm ci --prefix bridge --ignore-scripts --no-audit --no-fund
    node bridge/bot.mjs --check
    $env:SOUP_ROOM='海龟汤测试群'
    .\soup.exe -mode wechat

若 Chrome 在其他路径，设置 SOUP_CHROME 为浏览器程序绝对路径。检查命令只加载依赖并检查路径，不启动浏览器。桥接启动前会从本地已锁版本的网页版适配器移除关闭 Chrome 沙箱的参数。微信模式自动生成临时令牌并启动 Node 子进程，未向该进程传递模型 Key 或数据库连接配置。服务仅监听 127.0.0.1:18765。保持终端运行，按提示用机器人账号扫码，Ctrl+C 结束。登录受限时停止，先用 chat 模式。

测试群内用微信选人菜单 @机器人，依次发送「开始游戏」「他是故意杀人吗？」「提示」「我来还原 ……」。请另一位玩家交叉提问。普通闲聊、私聊和其他群应无响应。适配器按群名筛选，同名群也能匹配，按昵称推断 @，重名或手输可能误判。微信重登群 ID 可能变化。当前只配置一个群名。未在真实微信账号上验收。

## 4. 题库和存储

复制 puzzle.json 修改。Title、Surface、Solution 分别是标题、汤面、汤底。也可以仅将这三个字段存入 data/raw.json，运行下列命令生成草稿，人工核实后启用。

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

数据库脚本在本地 Docker 临时启动独立 postgres:17-alpine，回环随机端口免密，仅在可信单用户主机运行，结束自动停止。无 Docker 时普通 go test 跳过数据库项。smoke 使用编译好的 soup.exe、模拟微信事件和本机模拟模型，不访问微信或真实模型。详见 TODO.md。
