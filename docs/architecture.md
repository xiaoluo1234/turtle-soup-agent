# 海龟汤主持人架构

## 一条消息如何完成一轮推理

以“乙 @机器人 还原 他关闭了灯塔，船失去指引后触礁沉没”为例。

```mermaid
flowchart LR
  WX[微信群] --> Node[bridge/forward.mjs]
  Node --> HTTP[adapter/http]
  HTTP --> Queue[dispatcher]
  CLI[adapter/cli] --> Queue
  Queue --> App[application.Service]
  App --> Repo[game.Repository]
  Repo --> DB[内存或 PostgreSQL]
  App --> Judge[application.Judge]
  Judge --> Graph[Eino 工作流]
  Graph --> Model[agent.Model]
  Model --> Backend[Codex / OpenAI / 离线样例]
  App --> Rules[game.Session]
```

图中箭头代表运行时调用。编译时由调用方定义接口，bootstrap 负责选择实现。

1. 微信桥接过滤群名和 @，通过 POST /message 传入 ID、Group、User、Text、Mentioned。HTTP 负责令牌和请求体大小校验。CLI 直接构建相同消息。
2. dispatcher 按群 ID 哈希分到 32 个串行队列。同群有序，不同群可能落在同一队列。队列只在单进程内生效。
3. application.Service.Handle 通过 game.Repository 加载独立快照，已处理的消息返回 Duplicate=true。未命中时解析指令，去掉“还原”前缀。
4. 还原只提交当次推理、题目和事实。普通问答额外包含最近六轮问答。开局、提示、进度和完全相同的已答问题不调用模型。
5. agent/graph 用 Eino Chain 编排请求构造、模型调用和 JSON 解码。judge 与 evaluator 分别构造问答和还原请求。模型返回各事实匹配情况和因果是否完整。
6. game.Session.SubmitSolution 校验结果，计算权重，检查核心事实、因果和矛盾。只有通过后才公开汤底。非法判定或调用失败时应用层跳过保存。
7. 仓储一起保存对局和去重记录。桥接根据 Reply 和 Duplicate 决定是否发送。当前没有微信投递确认机制，发送失败后需重新发起提问。

## 修改功能时从哪里开始

| 需求 | 入口 | 验证 |
| --- | --- | --- |
| 改通关条件、提示顺序 | internal/domain/game、internal/domain/puzzle | 领域测试 |
| 新增指令 | internal/agent/intent、internal/application | 应用测试 |
| 调整模型输入 | internal/agent/memory、judge、evaluator、prompt | 模拟 API 和判题回归 |
| 新增模型 | 实现 agent.Model，在 internal/bootstrap 选择 | 集成测试 |
| 更换存储 | 实现 game.Repository，保持加载快照独立、保存原子性 | 旧快照和重连测试 |
| 新增平台 | internal/adapter，复用 dispatcher.Handle | 消息格式和去重测试 |

## 兼容性

根目录 main.go 和 cmd/server/main.go 都调用 bootstrap.Run。题目默认使用 puzzles/lighthouse.json，若根目录已有 puzzle.json 则优先保留用户文件。指定 -puzzle 可切换到其他文件。微信与 CLI 一次只加载一道题，新题不会替换已开始的对局快照。

PostgreSQL 继续使用 soup_games 和 soup_messages。migrations/001_initial.sql 从原初始化逻辑提取，通过 go:embed 随程序编译。已有库启动无需手动改表。当前没有多实例并发写入保护。

## H5 多人房间

web/src/views 下的大厅和房间通过 Pinia 管理状态。浏览器同源连接 /ws，首帧创建或加入，身份令牌只发给本人。internal/adapter/websocket 管理读写、心跳与同源检查。internal/domain/room 定义公开快照、座位、房主和局次。internal/application/rooms.go 负责连接生命周期与广播。

网页端每局使用随机 web: 分组键，复用 application.Service 的判题和持久化。每个房间只能有一个在途判题，网络与模型调用不持有房间锁，讨论可以并行。客户端只能收到公开 room.View 和自己的令牌，通关前不会下发汤底或评分事实。房间清理和短时恢复策略见 [联机说明](web.md)。
