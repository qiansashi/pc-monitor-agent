## 目标
- 在 Web 界面支持磁盘容量与速率单位可切换（MB/GB；速率为 KB/s、MB/s、GB/s）。
- 不改动后端数据结构，仅在前端渲染层做单位换算与展示。

## 前端改动
- 状态管理（`web/src/store/hardwareStore.ts`）
  - 新增字段：`diskUnit: 'GB' | 'MB'`、`diskSpeedUnit: 'KB/s' | 'MB/s' | 'GB/s'`
  - 新增方法：`setDiskUnit(unit)`、`setDiskSpeedUnit(unit)`
- 设置弹窗（`web/src/components/SettingsModal.tsx`）
  - 增加两个选择控件：磁盘容量单位（MB/GB）、磁盘速率单位（KB/s/MB/s/GB/s）
  - 保存时写入状态管理
- 磁盘组件（`web/src/components/DiskWidget.tsx`）
  - 根据 `diskUnit` 将 `total_gb/used_gb/free_gb` 转换展示：
    - GB：原值
    - MB：`valueGB * 1024`
  - 根据 `diskSpeedUnit` 将 `read_speed_kbs/write_speed_kbs` 转换展示：
    - KB/s：原值
    - MB/s：`kbs / 1024`
    - GB/s：`kbs / (1024*1024)`
  - 统一小数位（容量 1 位、速率 0–1 位）与单位后缀

## 验证步骤
- 运行前端开发：`cd web && npm install && npm run dev`
- 在设置中切换磁盘容量与速率单位，观察磁盘卡片的数值变化是否符合预期。

## 注意事项
- 后端保持现状：容量以 GB，速率以 KB/s 提供；前端仅负责转换。
- 不添加新文件，直接在现有组件中完成换算逻辑，保证改动最小。

## 交付
- 提交前端改动（store、SettingsModal、DiskWidget），附联调截图或数值变化说明。