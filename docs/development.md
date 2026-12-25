# 本机开发

准备 Go 1.25、Node.js 22 和 PowerShell 7。在仓库根目录执行以下命令。服务从当前目录读取 `puzzles/` 和 `web/dist/`。

```powershell
npm.cmd ci --prefix web
npm.cmd run build --prefix web
$env:DEEPSEEK_API_KEY = Read-Host "DeepSeek API Key" -MaskInput
$env:SOUP_HOST_PASSWORD = Read-Host "房主口令" -MaskInput
$env:SOUP_ADMIN_PASSWORD = Read-Host "独立管理密码" -MaskInput
go run ./cmd/server
```

两种口令各用至少 12 位随机字符。打开 [游戏首页](http://127.0.0.1:10000/) 或 [题库后台](http://127.0.0.1:10000/admin)。本机开发请留空 `RENDER_EXTERNAL_HOSTNAME`，使用默认端口。未配置数据库时，重启会丢失题库修改。需要持久化时使用[独立开发库](render.md)。

修改前端时，可另开终端运行 `npm.cmd run dev --prefix web`。Vite 将 `/api` 和 `/ws` 转发到 `127.0.0.1:10000`。要验证内置网页，请重新构建前端后访问 Go 服务。

## 回归检查

```powershell
go vet ./...
go test ./...
./test-db.ps1
```

`test-db.ps1` 需要 Docker，运行期间创建独立的临时 PostgreSQL 17 容器，结束后自动清理。

浏览器测试使用 Chrome。安装位置不同时设置 `SOUP_CHROME` 为浏览器可执行文件路径。先构建网页，然后在另一个终端执行以下命令。

```powershell
Push-Location web
try { node check-admin.mjs } finally { Pop-Location }

New-Item -ItemType Directory -Force data | Out-Null
$env:SOUP_HOST_PASSWORD = Read-Host "测试服务的房主口令" -MaskInput
node web/check.mjs
```

后台测试使用模拟接口。双人测试需要启动使用内置题目的临时服务，默认访问 `http://127.0.0.1:10000`，可用 `SOUP_TEST_URL` 覆盖。截图写入 `data/`。仅在需要真实判题时运行 `node web/check.mjs --live`，这会发送测试内容并产生模型费用。
