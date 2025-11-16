## 目标
- 在 Linux 环境下，为非 NVIDIA 显卡添加采集逻辑：
  - AMD：通过 `radeontop` 获取总体利用率
  - Intel：通过 `intel_gpu_top` 获取总体利用率（优先 JSON 输出）
- 保持现有 NVIDIA 采集（`nvidia-smi`）不变；多个供应商并存时合并结果返回

## 代码改动
- 文件：`internal/collector/gpu.go`
  1. 扩展可用性判断：
     - `checkAvailability()` 同时检查 `nvidia-smi(或 nvidia-smi.exe)`、`radeontop`、`intel_gpu_top`
     - 只要任一命令存在，即认为采集可用
  2. 在 `getGPUInfo()` 中按供应商逐一尝试：
     - NVIDIA：现有 `getNvidiaGPUInfo()`
     - AMD：新增 `getAmdGPUInfo()` 调用 `radeontop` 进行一次采样，解析总体利用率（无法取得频率与显存则置 0）
     - Intel：新增 `getIntelGPUInfo()` 尝试 `intel_gpu_top -J -s 1`（JSON），失败时回退文本解析，获取总体利用率（其它字段置 0）
  3. 兼容 Windows：仅处理 NVIDIA（`nvidia-smi.exe`），AMD/Intel 逻辑只在 Linux 走

## 解析策略（稳健）
- AMD（`radeontop`）：
  - 执行：`radeontop -d - -l 1`
  - 解析输出中 `gpu XX%` 的百分比作为 `UtilizationPercent`
  - 名称使用 `lspci | grep VGA` 的首条（若可用）或设为 `AMD GPU`
- Intel（`intel_gpu_top`）：
  - 首选执行：`intel_gpu_top -J -s 1`，从 JSON 中读取 `engines`/`busy` 汇总或 `overall`；失败则回退：`intel_gpu_top -s 1` 文本，解析 `busy XX%`
  - 名称使用 `lspci | grep VGA` 首条或设为 `Intel GPU`

## 字段约定
- `Temperature`、`FrequencyMHz`、`MemoryTotalGB`、`MemoryUsedGB`、`MemoryUsagePercent`：若无法采集，暂置 0
- `Name`：按供应商给出合理名称

## 验证
- 本地在 Windows 上编译通过（无法运行命令），确保代码健壮
- 在 Linux 测试环境中执行，观察 `/api/gpu` 返回包含 AMD/Intel 项的 `utilization_percent` 值

## 风险与回退
- 不同发行版命令输出格式差异较大；解析失败时记录 warn 日志并返回空集，避免影响其它供应商采集