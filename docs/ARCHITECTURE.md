# 系统架构说明

## 模块划分

| 模块 | 路径 | 职责 |
|------|------|------|
| 节点管理 | internal/node | SSH 连接、命令执行、连通性检测 |
| 资源采集 | internal/collector | 定时多节点并发采集 CPU/内存/磁盘/网络 |
| 数据存储 | internal/storage | SQLite 读写，nodes/metrics/alerts 表 |
| 数据分析 | internal/analyzer | 根据阈值判断异常并触发告警 |
| 告警 | internal/alert | 落库、日志、WebSocket 推送到前端 |
| API | api/handler, api/router | REST 接口与静态资源托管 |

## 数据流

1. **采集**：Collector 每 5 秒拉取节点列表，对每个节点起 Goroutine，通过 SSH 执行 `cat /proc/stat`、`free -m`、`df -h /`、`cat /proc/net/dev`，解析后得到 CPU/内存/磁盘/网络指标。
2. **落库与状态**：采集结果写 metrics 表，并更新节点 status（成功为 online，失败为 offline）；若失败则写入一条 offline 告警。
3. **分析**：新写入的 metric 通过 channel 送入 Analyzer，与配置的 CPU/内存/磁盘阈值比较，超阈值则写入 alerts 并触发 Emit。
4. **告警**：Emit 将告警写入 alerts 表、打日志，并通知所有订阅者；当前订阅者为 WebSocket hub，向已连接的前端推送 JSON。
5. **前端**：仪表盘轮询 dashboard 与历史接口；节点管理页轮询节点列表与 dashboard 做合并展示；告警中心拉取告警列表；可选连接 `/ws/alert` 接收实时告警。

## 数据库表（SQLite）

- **nodes**：id, hostname, ip, ssh_port, username, password, status, create_time
- **metrics**：id, node_id, cpu_usage, memory_usage, disk_usage, network_in, network_out, create_time
- **alerts**：id, node_id, alert_type, alert_level, message, create_time

表结构由 GORM AutoMigrate 在启动时创建/更新。

## 运行方式

- 后端：在项目根目录 `cloud-monitor` 下执行 `go run ./cmd/server` 或运行已编译的 `monitor-server.exe`。
- 前端开发：在 `web/frontend` 下 `npm run dev`，通过 Vite 代理访问后端。
- 生产：在 `web/frontend` 下 `npm run build` 后，由后端直接托管 `web/frontend/dist`，访问 8080 端口即可。
