# 轻量级云资源监控系统 - 运行说明

## 架构

- **监控端**：Windows 本机运行 `monitor-server`，提供 Web 控制台与 API。
- **被控端**：Linux 虚拟机（或任意 Linux 主机），通过 SSH 被采集资源数据。

## 环境要求

- Go 1.22+
- Node.js 18+（仅构建前端时需要）
- 被监控的 Linux 节点已开启 SSH，并可用账号密码登录

## 构建与运行

### 1. 后端

**Windows**：需在无 CGO 下编译（本工程使用纯 Go 的 SQLite 驱动）。请先执行 `build.bat`，或在当前终端执行：

```batch
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -o monitor-server.exe ./cmd/server
```

然后再运行生成的 `monitor-server.exe`。若直接执行 `go build` 可能报错：`Binary was compiled with 'CGO_ENABLED=0', go-sqlite3 requires cgo` 或 modernc/sqlite 的 `undefined` 符号。

若未指定配置文件，程序会使用默认配置（端口 8080、SQLite 文件 `monitor.db`、采集周期 5 秒）。

可选：在 `config/config.yaml` 中修改端口、数据库路径、采集间隔、告警阈值等。

启动：

```bash
monitor-server.exe
```

或在项目根目录（`cloud-monitor`）下：

```bash
go run ./cmd/server
```

**注意**：需在 `cloud-monitor` 目录下执行，以便正确找到 `config/` 与 `web/frontend/dist/`。

### 2. 前端

开发时单独跑前端（需先启动后端）：

```bash
cd web/frontend
npm install
npm run dev
```

浏览器访问 http://localhost:5173，Vite 会代理 `/api` 和 `/ws` 到后端。

生产部署时先构建前端，再由后端托管静态资源：

```bash
cd web/frontend
npm install
npm run build
```

构建产物在 `web/frontend/dist`。之后启动后端，访问 http://localhost:8080 即可使用完整监控界面。

### 3. 一键运行（推荐）

在项目根目录 `cloud-monitor` 下：

1. 已构建前端：`npm run build`（在 `web/frontend` 下执行过）
2. 启动服务：`monitor-server.exe` 或 `go run ./cmd/server`
3. 浏览器打开：http://localhost:8080

## 使用步骤

1. 打开 **节点管理**，添加 Linux 节点（IP、SSH 端口、用户名、密码）。
2. 系统每 5 秒通过 SSH 采集一次 CPU、内存、磁盘、网络等指标。
3. 在 **仪表盘** 查看实时曲线与节点状态；在 **告警中心** 查看触发的告警。
4. 告警规则：CPU/内存 > 90%、磁盘剩余 < 10%、节点离线时会产生告警，并可通过 WebSocket 推送到浏览器。

## 配置说明

`config/config.yaml` 示例：

```yaml
server:
  port: 8080
  mode: release

database:
  path: monitor.db

collector:
  interval_sec: 5
  retry_times: 3

analyzer:
  cpu_threshold: 90
  memory_threshold: 90
  disk_threshold: 10   # 剩余空间低于该百分比告警
```

未提供配置文件时，程序会使用上述默认值。
