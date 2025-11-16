## 目标
- 在 NetworkWidget 中同时展示每个网卡的 IPv4 地址、IPv6 地址与 MAC 地址。
- 后端响应提供结构化的 IPv4/IPv6 列表，前端按列表渲染。

## 后端改动（Go）
- 文件：`internal/collector/network.go`
  - `NetworkInterface` 结构新增字段：
    - `IPv4Addresses []string`（json: `ipv4_addresses`）
    - `IPv6Addresses []string`（json: `ipv6_addresses`）
  - 在 `getNetworkInfo()` 中解析 `iface.Addrs`：
    - 按是否包含 `":"` 判断 IPv6，包含 `'.'` 判断 IPv4
    - 去除 CIDR 后缀（`/` 之后）
    - 分别填充到 `IPv4Addresses` 与 `IPv6Addresses`
  - 保留现有 `ip_address` 字段以兼容旧前端

## 前端改动（React/TS）
- 类型定义：`web/src/types/hardware.ts`
  - 在 `NetworkInterface` 类型中新增 `ipv4_addresses: string[]`、`ipv6_addresses: string[]`
- 组件渲染：`web/src/components/NetworkWidget.tsx`
  - 在每个网卡卡片中增加三块信息：
    - IPv4（多行/多地址）
    - IPv6（多行/多地址）
    - MAC 地址（单行）
- 国际化（`web/src/i18n.ts`）：新增键
  - `label.ipv4`、`label.ipv6`、`label.mac`

## 验证
- 构建后端：`go build -o pc-monitor-agent ./cmd/agent`
- 构建前端：`cd web && npm run build`
- 访问：`http://localhost:8080/ui`，检查 Network 卡片是否显示 IPv4/IPv6/MAC
- 接口：`GET /api/network` 返回新字段 `ipv4_addresses`、`ipv6_addresses`。

## 注意
- 改动向后兼容：旧字段 `ip_address` 保留；前端优先使用新列表显示。