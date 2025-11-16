## 修复后端路由冲突
- 调整静态托管路径，避免与 `/api` 冲突：
  - 在 `internal/api/server.go` 中将 `s.router.Static("/", s.config.Web.StaticPath)` 改为 `s.router.Static("/ui", s.config.Web.StaticPath)`；或暂时注释掉静态托管，仅保留 API 与 `/metrics`。
- 确认在 `setupRoutes()` 末尾已调用 `s.setupMetricsRoutes()`。

## 启动后端并验证 API
- 初始化依赖：`go mod tidy`
- 构建：`go build -o pc-monitor-agent ./cmd/agent`
- 启动：`go run ./cmd/agent --config config.yaml`
- 验证：
  - `Invoke-WebRequest http://localhost:8080/api/health -UseBasicParsing | Select-Object -ExpandProperty Content`
  - `Invoke-WebRequest http://localhost:8080/api/system -UseBasicParsing | Select-Object -ExpandProperty Content`

## 前端联调（npm 已可用）
- 进入前端目录：`cd web`
- 安装依赖：`npm install`
- 开发预览：`npm run dev`
- 打开浏览器访问 `http://localhost:5173`，验证：
  - 顶部状态显示 Connected（WebSocket `/api/ws` 每 5s 推送）
  - CPU/内存折线图动态更新；磁盘/网络/GPU/风扇卡片按数据展示

## 生产构建与静态托管
- 构建发布包：`npm run build`
- 后端启用静态托管到 `/ui`：`s.router.Static("/ui", "./web/dist")`
- 访问 `http://localhost:8080/ui` 验证 UI 加载及数据更新

## Grafana/Prometheus 验证
- 指标端点：浏览 `http://localhost:8080/metrics`，检查 `pc_cpu_usage_percent` 等指标
- JSON Datasource：向 `POST http://localhost:8080/api/grafana` 发送 `targets`: `cpu_usage`、`memory_usage`，应返回含 `datapoints` 的 JSON

## 采集器自检（独立）
- 执行：`go run ./cmd/check`
- 期望输出 CPU/内存/磁盘/网络数据的 JSON，用于快速验证采集模块

## 性能观测
- 在运行 5 分钟内观察进程占用：CPU < 2%，内存 < 50MB；API 响应时间 < 100ms
- 说明：网络/磁盘速率当前为累计值占位，后续改为差分采样 `(Δbytes)/秒/1024` 获得真实速率

## 交付内容
- 后端启动日志、API 响应样例、前端联调截图（或描述）
- `/metrics` 指标与 Grafana JSON 返回样例
- 性能采样数据与结论