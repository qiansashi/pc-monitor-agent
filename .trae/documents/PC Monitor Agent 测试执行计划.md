## 前置条件

* 安装 `Go 1.21`、`Node.js 18+`、`npm`，Windows 环境使用 PowerShell。

* 端口 `8080` 未被占用；NVIDIA GPU 测试需安装并可访问 `nvidia-smi`。

* 依据示例复制配置文件：`config.yaml.example` → `config.yaml。`

## 必要修复（测试前必须完成）

* 修正 Prometheus/Grafana 代码编译问题：

  * 将 `internal/api/grafana.go:1` 的 `package main` 改为 `package api`，并引入需要的数据类型。

  * 在 `internal/api/server.go` 初始化路由时调用 `setupMetricsRoutes()`（当前未调用，见 `internal/api/server.go:48-78`）。

* 说明：如果不修复，上游 `go build` 会失败，无法执行后续测试。

## 后端构建与运行

* 初始化依赖：`go mod tidy`

* 构建二进制：`go build -o pc-monitor-agent ./cmd/agent`

* 运行服务：`./pc-monitor-agent --config config.yaml`

* 观察启动日志，确认监听地址与周期采样正确。

## API 接口验证

* 健康检查：`Invoke-WebRequest http://localhost:8080/api/health`，期望返回 `{status:"healthy"}`。

* 系统信息：`Invoke-WebRequest http://localhost:8080/api/system`，检查包含 `cpu/memory/disk/network` 键；在 Windows 上 `fans/pcie` 可能为空。

* 逐项接口：

  * `GET /api/cpu` 验证 `usage_percent/frequency_mhz/name`。

  * `GET /api/memory` 验证 `total_gb/used_gb/usage_percent`。

  * `GET /api/disk` 验证每盘的 `total_gb/used_gb/type`。

  * `GET /api/network` 验证接口 `download_kbs/upload_kbs/name`（当前为累计值，速率测试见性能部分）。

  * `GET /api/gpu` 在有 NVIDIA 且 `nvidia-smi` 可用时返回数据，否则为空。

## 前端开发预览

* 进入前端目录：`cd web`

* 安装依赖：`npm install`

* 开发服务器：`npm run dev`（Vite 代理到 `http://localhost:8080`）

* 打开 `http://localhost:5173` 验证：

  * 顶部连接状态为 Connected（WebSocket `/api/ws` 每 5s 推送）。

  * CPU/内存折线图动态更新；磁盘/网络/GPU/风扇卡片按数据展示。

* 生产构建：`npm run build` 后端会静态托管 `./web/dist`（见 `internal/config/config.go` 默认）。

## Docker 与 Compose（可选）

* 需要 Docker Desktop；Windows 上 `docker-compose.yml` 的 `/sys`、`/proc` 只适用于 Linux，建议先仅运行后端与前端，不挂载这些卷。

* 构建镜像：`docker build -t pc-monitor-agent:latest .`

* 运行：`docker run -p 8080:8080 pc-monitor-agent:latest`

* Compose（Linux 主机）：`docker-compose up -d`，验证 `8080/3000` 端口可访问。

## Grafana/Prometheus 验证

* 修复并注册 `setupMetricsRoutes` 后：

  * 访问 `http://localhost:8080/metrics`，应能看到 Prometheus 指标如 `pc_cpu_usage_percent`。

  * 使用 Grafana JSON Datasource 测试 `POST /api/grafana`，传入 target `cpu_usage/memory_usage`，收到 datapoints。

## 性能与资源占用

* 在服务运行 5 分钟内，观察：

  * 进程 CPU 使用率 < 2%，内存占用 < 50MB。

  * API 响应时间 < 100ms（本机测试可用 `ab`/`wrk` 或简单脚本进行）。

* 网络与磁盘速率真实值需用“差分采样”：以 1s 周期两次读取字节计数，计算 `(Δbytes)/秒/1024`，当前实现为累计值，仅用于展示，占位验证即可。

## 基础集成测试（建议新增）

* 启动一个内嵌 `httptest` 服务器，验证：

  * `GET /api/health` 返回 200。

  * `GET /api/cpu` 返回包含关键字段的 JSON。

  * WebSocket 连接可建立并在 5s 内收到一次消息。

* 为各 Collector 增加接口可用性与错误处理的单测（通过接口模拟返回或打桩）。

## 验收标准

* 后端可正常构建并运行，API 全部 200 返回且字段完整。

* 前端开发预览可连通，折线图与卡片动态更新。
  -（可选）Docker/Compose 下启动成功，Grafana 指标可采集。

* 资源占用满足约束，采样与推送节奏稳定。

## 执行输出

* 我将按上述步骤在本机执行并输出：

  * 构建日志、运行日志、关键 API 响应样例、前端连接截图（或描述）、性能采样数据。

  * 如遇编译错误（例如 `internal/api/grafana.go:1` 包名不匹配），将先按“必要修复”进行最小修改并重试测试。

