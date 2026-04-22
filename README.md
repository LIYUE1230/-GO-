# 轻量级云资源监控系统

本科毕业设计用：在 Windows 上运行监控服务，通过 SSH 采集 Linux 节点资源（CPU、内存、磁盘、网络），落库并做异常检测与告警，提供 Web 仪表盘与节点/告警管理。

## 技术栈

- 后端：Go 1.22、Gin、GORM、SQLite、SSH（golang.org/x/crypto/ssh）
- 前端：Vue3、Element Plus、ECharts

## 快速开始

**Windows 构建说明**：本工程使用纯 Go 的 SQLite 驱动（无需 CGO）。在 Windows 上请用下面任一方式编译，否则可能报错 `go-sqlite3 requires cgo` 或 `undefined: Xsqlite3_*`：

```batch
# 方式一：使用脚本（推荐）
build.bat

# 方式二：手动设置环境变量后编译
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -o monitor-server.exe ./cmd/server
```

```bash
# 后端（若已按上面在 Windows 正确设置环境再执行）
cd cloud-monitor
go build -o monitor-server.exe ./cmd/server

# 前端（首次需构建，供后端托管）
cd web/frontend && npm install && npm run build && cd ../..

# 启动（在 cloud-monitor 目录下）
./monitor-server.exe
```

浏览器访问 http://localhost:8080。在「节点管理」中添加 Linux 节点（IP、SSH 用户名/密码），即可在仪表盘查看实时曲线与告警。

详细说明见 [docs/README.md](docs/README.md)，架构见 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)。
