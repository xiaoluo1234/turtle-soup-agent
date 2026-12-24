# 开发与回归

从仓库根目录运行，使用 Go 1.25、Node 20。微信依赖安装见 [README](../README.md)。

## 日常验证

    go fmt ./...
    go vet ./...
    go test -count=1 ./...
    go build -o soup.exe ./cmd/server
    node --test bridge/forward.test.mjs
    node bridge/smoke.mjs

普通 go test 在未提供 SOUP_TEST_DATABASE_URL 时跳过两项数据库测试。运行 ./test-db.ps1 可在临时 Docker PostgreSQL 中验证重连去重及旧 JSON 快照恢复。脚本使用仅本机回环可见的临时免密端口，请在可信机器上执行。

## 真实模型与微信

    node bridge/smoke.mjs --codex

这条命令使用真实 Codex 登录额度，模拟微信群事件，不会向群内发消息。真实微信需要独立测试群，按 README 进行扫码和交叉提问。检查其他群、私聊和未 @ 的消息均不触发回复。

## 开发约定

- 领域包只依赖标准库和领域类型。业务规则优先写领域测试。
- 模型改变时同时检查提示词、输出结构和非法响应处理。提示词编译进程序，修改后需要重新构建。
- 修改 Session 的 JSON 字段前先补旧快照恢复测试。任何存储实现都不能提前暴露未保存的状态。
