# 网页游戏架构

```mermaid
flowchart LR
  UI[Vue 页面] -->|/ws| Rooms[房间服务]
  UI -->|/api/puzzles| Library[题库]
  Admin[题库后台] -->|/api/admin| Library
  Rooms -->|开局选题| Library
  Rooms --> Game[对局服务]
  Game --> Rules[领域规则]
  Game --> Graph[判题工作流]
  Graph --> Model[DeepSeek]
  Library -->|分析题目| Model
  Game --> Repo[对局仓储]
```

## 一次还原如何判定

1. 浏览器通过同源 WebSocket 提交 `solve` 操作。房间服务校验身份、对局状态和额度。
2. 对局服务按消息标识检查重复请求，读取开局时保存的题目与推理进度。
3. 判题工作流依据汤底、关键事实和玩家陈述识别命中点、因果关系及矛盾。领域规则核对核心事实、因果、冲突和及格分。
4. 服务端保存判定结果并同步给房间成员。未通过时保留对局，通关后结算排行。

讨论只在房间内广播。提示由题目预设，重复提问命中已有答案时直接复用。这些路径无需调用模型。

## 代码位置

| 目录 | 责任 |
| --- | --- |
| `cmd/server`、`internal/bootstrap`、`internal/config` | 读取配置，初始化模型、仓储和 HTTP 服务 |
| `internal/adapter` | 处理网页、WebSocket、公开题目和管理请求 |
| `internal/application` | 协调房间、判题、选题和题库版本更新 |
| `internal/domain` | 维护房间成员、对局状态、题目校验和评分规则 |
| `internal/agent` | 组织题目分析、问答和还原评估，嵌入提示词 |
| `internal/infrastructure` | 接入 DeepSeek、内存和 PostgreSQL 仓储 |
| `web/src` | 展示大厅、房间、选题和题库管理页面 |

## 数据边界

公开接口 `GET /api/puzzles` 只返回已发布题目的 ID、标题、难度、分类和汤面。汤底、事实及草稿由管理接口保护。

房间成员、连接与每日计数保存在单个进程中。题库和对局快照可以分库存储。保存快照后，重启仍会丢失房间及连接。详见[部署配置](render.md)。
