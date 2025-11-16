## 前置条件
- Windows 环境，已安装 `Go 1.21`；若需前端联调需安装 `Node.js 18+` 与 `npm`。
- 端口 `8080` 可用；如需 GPU 测试，确保 `nvidia-smi` 已安装并可执行。
- 复制示例配置：将 `config.yaml.example` 保存为根目录 `config.yaml`。

## 代码调整（先修后测）
- 解决 Gin 通配符与 `/api` 路由冲突：
  - 将静态托管改为 `s.router.Static("/ui", s.config.Web.StaticPath)` 或暂时移除静态托管；后续前端访问走 `/ui` 前缀。
- 确保指标路由注册：在 `internal/api/server.go` 的路由初始化中调用 `setupMetricsRoutes()`。

## 后端构建与运行
- 初始化依赖：`go mod tidy`
- 构建二进制：`go build -o pc-monitor-agent ./cmd/agent`
- 运行（开发模式可直接运行源码）：`go run ./cmd/agent --config config.yaml`
- 观察日志：应显示“Starting PC Monitor Agent”“Starting hardware collectors”，无 panic。

## API 接口验证
- 健康检查：`Invoke-WebRequest http://localhost:8080/api/health -UseBasicParsing | Select-Object -ExpandProperty Content`
  - 期望 `{"status":"healthy"}`。
- 全量信息：`Invoke-WebRequest http://localhost:8080/api/system -UseBasicParsing | Select-Object -ExpandProperty Content`
  - 检查包含 `cpu/memory/disk/network` 键；Windows 上 `fans/pcie` 可能为空。
- 逐项接口：
  - `GET /api/cpu`、`/api/memory`、`/api/disk`、`/api/network`、`/api/gpu`、`/api/fans`、`/api/pcie` 验证字段格式与取值范围。

## 采集器自检（独立程序）
- 执行：`go run ./cmd/check`
- 期望输出 JSON，包含 CPU、内存、磁盘、网络等数据；用于快速验证采集模块独立工作正常。

## 前端联调（可选，需 Node/npm）
- 进入前端目录：`cd web`
- 安装依赖：`npm install`
- 开发预览：`npm run dev`（Vite 代理到 `http://localhost:8080`）
- 浏览器访问 `http://localhost:5173`：
  - 顶部状态显示 Connected（WebSocket `/api/ws` 每 5s 推送）。
  - CPU/内存折线图动态更新；磁盘/网络/GPU/风扇卡片按数据展示。
- 生产构建：`npm run build`；后端启用 `s.router.Static("/ui", ...)` 后访问 `http://localhost:8080/ui`。

## Grafana/Prometheus 验证
- 指标端点：`http://localhost:8080/metrics` 应能看到如 `pc_cpu_usage_percent`。
- Grafana JSON Datasource：向 `POST /api/grafana` 发送 targets `cpu_usage`、`memory_usage`，返回 `datapoints`。

## 性能与资源占用
- 运行 5 分钟观测：
  - 进程 CPU < 2%，内存 < 50MB。
  - API 响应时间 < 100ms（本机测可用 PowerShell 简单循环或 `wrk/ab`）。
- 说明：网络/磁盘速率当前为“累计字节”占位值，真实速率后续通过差分采样 `(Δbytes)/秒/1024` 修正。

## Docker（可选，Windows 上先仅运行后端）
- 构建镜像：`docker build -t pc-monitor-agent:latest .`
- 运行容器：`docker run -p 8080:8080 pc-monitor-agent:latest`
- 注：`docker-compose.yml` 的 `/sys`、`/proc` 卷适用于 Linux 主机，Windows 请先不挂载。

## 验收标准
- 后端可正常启动，所有 `/api/*` 接口 200 返回且字段完整。
- 自检程序输出包含 CPU/内存/磁盘/网络有效数据。
- （可选）`/metrics` 可抓取，Grafana JSON 查询返回 `datapoints`。
- （可选）前端预览正常显示并实时更新。

## 交付输出
- 构建与运行日志、关键 API 响应样例、自检 JSON 输出。
- 若遇错误（如路由通配符冲突或缺少 `npm`），记录并按“代码调整/环境准备”修复后重试。