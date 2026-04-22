# PROJECT_ARCHITECTURE.md
# 轻量级云资源监控系统 — 全局架构与开发规范

> 本文档供 AI 辅助开发时快速建立项目上下文，涵盖技术栈、目录结构、核心数据流、编码约定及已知技术债。

---

## 1. 项目概述

一个 **单体全栈** 监控系统，后端用 Go 通过 SSH 采集 Linux 节点的 CPU / 内存 / 磁盘 / 网络指标，前端用 Vue 3 展示实时曲线、节点状态和告警信息。

- 后端监控服务运行在 Windows 本机，监听 `:8080`
- 被监控端为任意可 SSH 登录的 Linux 主机
- 生产部署：后端直接托管前端 `dist`，单端口访问

---

## 2. 技术栈总览

### 2.1 后端（Go 1.22）

| 层次 | 技术 | 说明 |
|------|------|------|
| HTTP 框架 | Gin v1.9 | 路由、中间件、静态资源托管 |
| ORM | GORM v1.25 | AutoMigrate 建表，Repository 模式封装 CRUD |
| 数据库 | SQLite（modernc/sqlite，纯 Go，无 CGO） | 单文件 `monitor.db` |
| WebSocket | gorilla/websocket v1.5 | 实时告警推送到前端 |
| SSH 采集 | golang.org/x/crypto/ssh | 执行远程命令采集指标 |
| 配置 | gopkg.in/yaml.v3 | `config/config.yaml`，缺失时使用硬编码默认值 |
| 日志 | 标准库 `log.Logger` 封装 | `pkg/logger`，分 Info / Error 两级 |

> ⚠️ `go.mod` 中存在 `gorm.io/driver/mysql` 和 `go-sql-driver/mysql`，为多余依赖，实际未使用。

### 2.2 前端（Node.js 18+）

| 层次 | 技术 | 说明 |
|------|------|------|
| 框架 | Vue 3.4，Composition API，`<script setup>` | 全部视图使用 setup 语法糖 |
| UI 组件库 | Element Plus 2.4（中文语言包） | 全量引入，全局覆盖样式 |
| 图表 | ECharts 5.4 | 手动 init/dispose，时间轴折线图 + 饼图 |
| 路由 | Vue Router 4.2，HTML5 History 模式 | 导航守卫做 token 鉴权 |
| HTTP | Axios 1.6，统一封装实例 | 见 `src/api/index.js` |
| 状态管理 | 无 Pinia/Vuex，localStorage + composables | token 存 localStorage，跨组件逻辑用 composable |
| 构建 | Vite 5.0 + @vitejs/plugin-vue | 开发端口 5173，代理 `/api` 和 `/ws` 到 8080 |
| 样式 | 原生 CSS + CSS 自定义属性 | 无 Tailwind/SCSS，设计 token 集中在 `variables.css` |

---

## 3. 目录结构

```
cloud-monitor/
├── cmd/server/main.go          # 程序唯一入口，组装所有模块并启动 HTTP 服务
├── config/config.yaml          # 运行时配置（端口、阈值、采集间隔）
├── build.bat                   # Windows 一键编译脚本（CGO_ENABLED=0）
│
├── pkg/                        # 无业务依赖的公共包
│   ├── config/config.go        # 配置加载，暴露全局 config.Cfg
│   ├── logger/logger.go        # logger.Info / logger.Error
│   └── utils/time.go           # 时间格式化工具函数
│
├── internal/                   # 核心业务逻辑（不对外暴露）
│   ├── node/ssh.go             # SSH 连接封装，执行远程命令，返回 stdout
│   ├── collector/collector.go  # 定时采集器，并发 goroutine 拉取各节点指标
│   ├── analyzer/analyzer.go    # 消费 metricCh channel，与阈值比较，触发告警
│   ├── alert/
│   │   ├── alert.go            # Emit() 函数 + Subscribe() 订阅者模式
│   │   ├── webhook.go          # FireWebhooks 订阅者，HTTP POST 回调
│   │   └── ws.go               # WebSocket Hub，BroadcastAlert 订阅者
│   └── storage/
│       ├── db.go               # GORM 初始化，AutoMigrate
│       ├── model.go            # 所有数据模型定义（Node/Metric/Alert/AlertRule/Webhook）
│       ├── node_repo.go        # Node CRUD
│       ├── metric_repo.go      # Metric 写入与查询
│       ├── alert_repo.go       # Alert 写入与查询
│       ├── alert_rule_repo.go  # AlertRule CRUD
│       ├── webhook_repo.go     # Webhook CRUD
│       ├── seed.go             # 初始化演示节点数据
│       └── demo_refresh.go     # 定时写入演示指标（演示模式）
│
├── api/
│   ├── handler/                # HTTP Handler，每个文件对应一个业务域
│   │   ├── auth.go             # POST /api/auth/login
│   │   ├── node.go             # 节点 CRUD
│   │   ├── node_exec.go        # POST /api/node/:id/exec 远程执行
│   │   ├── node_info.go        # GET /api/node/:id/probe 主机信息探测
│   │   ├── metric.go           # 指标查询（latest/dashboard/history）
│   │   ├── alert.go            # 告警列表与统计
│   │   ├── alert_rule.go       # 告警规则 CRUD
│   │   └── webhook.go          # Webhook CRUD
│   └── router/router.go        # 路由注册 + authMiddleware + corsMiddleware
│
├── docs/
│   ├── PROJECT_ARCHITECTURE.md # 本文档
│   ├── ARCHITECTURE.md         # 原始架构说明（数据流、表结构、运行方式）
│   └── README.md               # 运行说明
│
└── web/frontend/               # Vue 3 前端
    ├── index.html
    ├── vite.config.js          # Vite 配置，开发代理
    ├── package.json
    └── src/
        ├── main.js             # 前端入口，注册 ElementPlus + Router，挂载 App
        ├── App.vue             # 根组件：侧边栏布局 + <router-view>，初始化 WebSocket
        ├── router/index.js     # 路由表 + beforeEach 鉴权守卫
        ├── api/index.js        # Axios 实例封装，所有 API 方法定义
        ├── composables/
        │   └── useAlertWs.js   # WebSocket 连接 composable，自动重连
        ├── views/              # 页面级组件（无独立 components/ 目录）
        │   ├── Login.vue
        │   ├── Dashboard.vue   # 仪表盘，ECharts 趋势图，5s 轮询
        │   ├── Nodes.vue       # 节点管理，增删查，5s 轮询
        │   ├── RemoteExec.vue  # 远程命令执行
        │   └── Alerts.vue      # 告警中心（记录/规则/Webhook 三 Tab）
        └── assets/styles/
            ├── variables.css   # 全局 CSS 自定义属性（设计 token）
            └── global.css      # CSS reset + Element Plus 全局样式覆盖
```

---

## 4. 后端 API 路由总览

所有接口前缀 `/api`，除登录外均需 `Authorization: Bearer <token>` 请求头。

```
POST   /api/auth/login            登录，返回 token

GET    /api/node/list             节点列表
POST   /api/node/add              添加节点
GET    /api/node/:id              获取单个节点
DELETE /api/node/:id              删除节点
GET    /api/node/:id/probe        探测节点，返回 OS/内核/CPU核数/内存/运行时长
POST   /api/node/:id/exec         远程执行脚本，timeout 60s

GET    /api/metric/latest         最新一条指标（可选 ?node_id=）
GET    /api/metric/dashboard      仪表盘汇总（节点总数/在线数/24h告警/最新指标列表）
GET    /api/metric/history/:id    历史指标（支持 limit/start_time/end_time 参数）

GET    /api/alert/list            告警列表（支持 limit/level/start_time/end_time）
GET    /api/alert/stats           告警统计
GET    /api/alert/rule/list       告警规则列表
POST   /api/alert/rule/add        添加告警规则
PUT    /api/alert/rule/:id        更新告警规则
DELETE /api/alert/rule/:id        删除告警规则

GET    /api/webhook/list          Webhook 列表
POST   /api/webhook/add           添加 Webhook
PUT    /api/webhook/:id           更新 Webhook
DELETE /api/webhook/:id           删除 Webhook

GET    /ws/alert                  WebSocket，实时告警推送（无需 token）
```

---

## 5. 前端核心开发规范

### 5.1 如何新增一个页面

1. 在 `src/views/` 下新建 `MyPage.vue`，使用 `<script setup>` 语法。
2. 在 `src/router/index.js` 的 `routes` 数组中添加路由记录：
   ```js
   {
     path: '/my-page',
     name: 'MyPage',
     component: () => import('../views/MyPage.vue'),
     meta: { title: '页面标题', auth: true }  // auth: false 则不需要登录
   }
   ```
3. 在 `App.vue` 的 `<nav class="nav-menu">` 中添加导航链接：
   ```html
   <router-link to="/my-page" class="nav-item" :class="{ active: route.path === '/my-page' }">
     <span class="nav-icon" v-html="iconXxx"></span>
     <span class="nav-label">页面标题</span>
   </router-link>
   ```
4. 图标使用内联 SVG 字符串，参考 `App.vue` 中已有的 `iconDashboard` 等变量写法。

### 5.2 如何调用后端接口

所有接口调用统一通过 `src/api/index.js`，**不要在组件里直接使用 axios**。

**新增接口方法**（在 `api/index.js` 对应的 `xxxApi` 对象中添加）：
```js
export const myApi = {
  list: () => client.get('/api/my-resource'),
  create: (body) => client.post('/api/my-resource', body),
  update: (id, body) => client.put(`/api/my-resource/${id}`, body),
  remove: (id) => client.delete(`/api/my-resource/${id}`),
}
```

**在组件中调用**：
```js
import { myApi } from '../api'

myApi.list()
  .then((res) => {
    if (res.data.code === 0) {
      data.value = res.data.data || []
    } else {
      ElMessage.error(res.data.msg || '请求失败')
    }
  })
  .catch(() => ElMessage.error('网络错误'))
```

**统一响应格式**：
```json
{ "code": 0, "msg": "ok", "data": { ... } }
```
`code === 0` 为成功，其他值为业务错误，`msg` 为错误描述。

**Token 处理**：由 Axios 请求拦截器自动注入，无需手动处理。401 响应由响应拦截器自动跳转登录页。

### 5.3 样式编写规范

- **优先使用 CSS 自定义属性**，所有颜色、间距、圆角、阴影均在 `variables.css` 中定义：
  ```css
  /* 颜色 */
  var(--color-primary)        /* 主色紫 #7928ca */
  var(--color-bg-elevated)    /* 卡片白色背景 */
  var(--color-text)           /* 主文字色 */
  var(--color-text-tertiary)  /* 辅助文字色 */
  var(--color-border-light)   /* 边框色 */

  /* 间距 */
  var(--space-sm)   /* 8px */
  var(--space-md)   /* 16px */
  var(--space-lg)   /* 24px */
  var(--space-xl)   /* 32px */

  /* 圆角 */
  var(--radius-md)  /* 10px */
  var(--radius-lg)  /* 14px */

  /* 阴影 */
  var(--shadow-md)  /* 卡片默认阴影 */
  ```

- 每个视图使用 `<style scoped>`，避免样式污染。
- 覆盖 Element Plus 组件样式时，在 scoped 内使用 `:deep(.el-xxx)`，或在 `global.css` 中全局覆盖。
- 页面容器统一使用 `class="xxx-page page-container"`，`.page-container` 已在 `global.css` 定义。
- 卡片容器统一使用 `.content-card` 样式（白底、圆角、阴影），各页面自行在 scoped 中定义，风格保持一致。

### 5.4 如何新增后端接口

1. 在 `internal/storage/` 对应的 `*_repo.go` 中添加数据库操作函数。
2. 在 `api/handler/` 对应文件（或新建文件）中添加 Handler 函数，统一用以下格式返回：
   ```go
   c.JSON(200, gin.H{"code": 0, "msg": "ok", "data": result})
   // 错误时：
   c.JSON(200, gin.H{"code": 400, "msg": "错误描述"})
   ```
3. 在 `api/router/router.go` 的 `Setup()` 函数中注册路由（需鉴权的放在 `api.Use(authMiddleware())` 之后）。

### 5.5 ECharts 使用约定

- 图表实例用组件级变量（`let chart`）持有，**不要**放进 `ref`（会被 Vue 代理，影响性能）。
- 必须在 `onUnmounted` 中调用 `chart?.dispose()` 释放实例。
- 初始化时机：在 `onMounted` 内用 `setTimeout(fn, 150)` 延迟，确保 DOM 已渲染完成。
- 时间轴数据格式：`[[timestamp_ms, value], ...]`，`xAxis.type` 设为 `'time'`。

### 5.6 WebSocket 告警

`useAlertWs` composable 在 `App.vue` 根组件调用，整个应用生命周期内保持连接，断线后 5 秒自动重连。如需在其他地方响应告警事件（如更新列表），可扩展该 composable 暴露一个响应式状态或事件总线，**不要重复创建 WebSocket 连接**。

---

## 6. 数据流简图

```
Linux 节点
    │  SSH
    ▼
Collector（每 5s，并发 goroutine）
    │  MetricSnapshot
    ▼
storage.SaveMetric()  ──►  metrics 表
    │  metricCh（buffered channel, cap=64）
    ▼
Analyzer（消费 channel）
    │  超阈值
    ▼
alert.Emit()
    ├──► storage（写 alerts 表）
    ├──► BroadcastAlert（WebSocket Hub → 前端）
    └──► FireWebhooks（HTTP POST → 钉钉/企微等）

前端
    ├── 轮询（5s）：/api/metric/dashboard, /api/node/list
    ├── 按需：/api/metric/history/:id（图表时间范围）
    └── WebSocket：/ws/alert（实时告警弹窗）
```

---

## 7. 数据库表结构

```sql
-- 节点
nodes (id, hostname, ip, ssh_port, username, password, status, create_time)

-- 采集指标
metrics (id, node_id, cpu_usage, memory_usage, disk_usage, network_in, network_out, create_time)

-- 告警记录
alerts (id, node_id, alert_type, alert_level, message, create_time)

-- 告警规则
alert_rules (id, name, metric_type, operator, threshold, alert_level, message_tpl, enabled, create_time)

-- Webhook 通知
webhooks (id, name, url, template, enabled, create_time)
```

表结构由 GORM `AutoMigrate` 在启动时自动创建/更新，无需手动执行 SQL。

---

## 8. 配置说明

`config/config.yaml`（缺失时使用括号内默认值）：

```yaml
server:
  port: 8080          # HTTP 监听端口
  mode: release       # gin 模式：debug / release

database:
  path: monitor.db    # SQLite 文件路径（相对于工作目录）

collector:
  interval_sec: 5     # 采集间隔（秒）
  retry_times: 3      # SSH 失败重试次数

analyzer:
  cpu_threshold: 90       # CPU 使用率告警阈值（%）
  memory_threshold: 90    # 内存使用率告警阈值（%）
  disk_threshold: 10      # 磁盘剩余空间告警阈值（%，低于此值告警）
```

---

## 9. 已知技术债与注意事项

| 编号 | 问题 | 位置 | 风险等级 |
|------|------|------|----------|
| T1 | SSH 密码明文存储在数据库，API 传输也是明文 | `storage/model.go`, `api/handler/node.go` | 高 |
| T2 | 认证 token 为静态值，无过期机制，无多用户 | `api/handler/auth.go`, `api/router/router.go` | 高 |
| T3 | `api/index.js` 中 `wsAlertUrl()` 函数为死代码，未被任何地方调用 | `src/api/index.js` | 低 |
| T4 | `go.mod` 中 mysql 驱动为多余依赖 | `go.mod` | 低 |
| T5 | 告警列表无分页，固定拉取 100 条 | `src/views/Alerts.vue`, `api/handler/alert.go` | 中 |
| T6 | 表单校验为手动 if 判断，未使用 Element Plus rules 机制 | `Nodes.vue`, `Alerts.vue` | 低 |
| T7 | Dashboard 每 5s 轮询时并发发起多个 history 请求（全部节点模式下） | `src/views/Dashboard.vue` | 中 |
| T8 | 无独立 `components/` 目录，所有 UI 逻辑集中在 `views/`，复用性差 | `src/views/` | 低 |
| T9 | Header 中用户名硬编码为 `admin`，未从 token/接口获取真实用户信息 | `src/App.vue` | 低 |

---

## 10. 本地开发启动

```bash
# 后端（在 cloud-monitor/ 目录下）
go run ./cmd/server

# 前端（在 cloud-monitor/web/frontend/ 目录下）
npm install
npm run dev
# 访问 http://localhost:5173

# 生产构建
npm run build
# 然后启动后端，访问 http://localhost:8080
```

Windows 编译：
```batch
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -o monitor-server.exe ./cmd/server
```
