## 目标
- 磁盘容量单位默认以 GB 显示，并在选择项中新增 TB。
- 网络速度单位默认以 MB/s 显示。
- 磁盘速度单位默认以 MB/s 显示。

## 改动
- 状态管理 `web/src/store/hardwareStore.ts`
  - 将 `diskUnit` 类型改为 `'GB' | 'MB' | 'TB'`
  - 默认值：`diskUnit: 'GB'`，`netSpeedUnit: 'MB/s'`，`diskSpeedUnit: 'MB/s'`
- 设置面板 `web/src/components/SettingsModal.tsx`
  - 在磁盘容量单位下拉中新增 TB 选项
- 磁盘组件 `web/src/components/DiskWidget.tsx`
  - `cap()` 逻辑支持 TB：`GB` 原值，`MB = GB * 1024`，`TB = GB / 1024`

## 验证
- `cd web && npm run build` 构建通过
- 运行前端，默认显示：
  - 容量单位为 GB（可切换 TB/MB）
  - 网络速度单位显示为 MB/s
  - 磁盘速度单位显示为 MB/s