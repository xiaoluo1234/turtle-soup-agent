# 海龟汤主持人

[进入游戏](https://turtle-soup-agent.onrender.com) · [管理题库](https://turtle-soup-agent.onrender.com/admin)

1–8 人在浏览器里一起推理。输入昵称即可建房并分享邀请链接，房间成员均可推荐题目、选题开局，玩家通过提问、讨论和提示逐步还原故事。DeepSeek 负责理解问题和还原内容，服务端按题目设定的核心事实和分值判定通关。

| 想做什么 | 从这里开始 |
| --- | --- |
| 创建房间、邀请朋友、查看线索和排行 | [玩法与邀请](docs/web.md) |
| 录入题目、批量分析、审核发布和备份 | [题库管理](docs/library.md) |
| 在本机启动和测试 | [开发指南](docs/development.md) |
| 了解判题流程、模块和存储 | [架构说明](docs/architecture.md) |
| 配置密钥、数据库和发布流程 | [Render 部署](docs/render.md) |

网页使用 Vue 3 和 TypeScript，Go 服务同时提供静态页面、HTTP 接口和 WebSocket。生产构建使用根目录的 [Dockerfile](Dockerfile)。

**发布前请确认没有进行中的对局。** 房间保存在内存中，服务重启会结束当前房间。题库需要配置 PostgreSQL 才能跨重启保存修改。
