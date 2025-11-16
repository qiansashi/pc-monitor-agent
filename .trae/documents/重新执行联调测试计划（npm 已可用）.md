## 修复后端路由冲突
- 检查并调整静态托管，避免与 `/api` 冲突：在 `internal/api/server.go` 将 `s.router.Static("/", s.config.Web.StaticPath)` 改为 `s.router.Static("/ui", s.config.Web.StaticPath)`；必要时先暂时移除静态托管，仅保留 API 与 `/metrics`。
- 确认路由末尾调用 `s.setupMetricsRoutes()`，保证 `/metrics` 与 Grafana JSON 接口可用。

## 后端构建与运行
- 初始化依赖：`go mod tidy`
- 构建：`go build -o pc-monitor-agent ./cmd/agent`
- 启动：`go run ./cmd/agent --config config.yaml`
- 验证：
  - `Invoke-WebRequest http://localhost:8080/api/health -UseBasicParsing | Select-Object -ExpandProperty Content`
  - `Invoke-WebRequest http://localhost:8080/api/system -UseBasicParsing | Select-Object -ExpandProperty Content`

## 采集器自检（独立）
- 执行：`go run ./cmd/check`
- 期望输出包含 CPU/内存/磁盘/网络的 JSON，快速验证采集模块。

## 前端联调（npm 已可用）
- 进入前端目录：`cd web`
- 安装依赖：`npm install`
- 开发预览：`npm run dev`
- 访问 `http://localhost:5173` 验证：
  - 顶部显示 Connected（WebSocket `/api/ws` 每 5s 推送）
  - CPU/内存折线图动态更新；磁盘/网络/GPU/风扇卡片按数据展示

## 生产构建与静态托管
- 构建发布包：`npm run build`
- 后端启用静态托管到 `/ui`：`s.router.Static("/ui", "./web/dist")`
- 访问 `http://localhost:8080/ui` 验证 UI 加载与实时数据更新。

## Grafana/Prometheus 验证
- 指标端点：`http://localhost:8080/metrics`（如 `pc_cpu_usage_percent`）
- JSON Datasource：`POST http://localhost:8080/api/grafana`，`targets` 包含 `cpu_usage`、`memory_usage`，验证返回 `datapoints`。

## 性能观测
- 连续运行 5 分钟：CPU < 2%，内存 < 50MB；接口响应 < 100ms。
- 说明：网络/磁盘速率当前为累计值占位，后续通过差分采样 `(Δbytes)/秒/1024` 修正为真实速率。

## 交付内容
- 后端启动日志、关键 API 响应样例、自检 JSON 输出。
- 前端联调结果（连接状态与图表更新的截图或描述）。
- `/metrics` 指标与 Grafana JSON 返回样例。
- 性能采样数据与结论。