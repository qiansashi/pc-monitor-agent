## 目标
- 即使后端无数据（风扇为空或无可用 GPU），仍在 Web 中显示 Fan/GPU 卡片，并在卡片内显示“未检测到设备”提示。
- 保持已有折线图逻辑：仅当有数据时绘制；无数据时显示占位提示而不报错。

## 前端改动
- App 渲染逻辑（`web/src/App.tsx`）
  - 现状：`{data.gpu && data.gpu.gpus.length > 0 && <GPUWidget ...>}` 与 `{data.fans && data.fans.fans.length > 0 && <FanWidget ...>}`；无数据时不渲染卡片。
  - 修改：始终渲染组件，传入空集合作为默认值：
    - `<GPUWidget data={data.gpu ?? { gpus: [] }} />`
    - `<FanWidget data={data.fans ?? { fans: [] }} />`

- FanWidget（`web/src/components/FanWidget.tsx`）
  - 在列表部分前增加空状态判断：当 `data.fans.length === 0`，显示占位块：
    - 文案：`t('message.no_devices')`
    - 样式：`text-gray-600 dark:text-gray-400`，卡片内居中提示
  - 历史折线图仅在有对应风扇数据时渲染；无数据不绘制图表。

- GPUWidget（`web/src/components/GPUWidget.tsx`）
  - 在列表部分前增加空状态判断：当 `data.gpus.length === 0`，显示占位块同上。
  - 使用率与显存折线图仅在有数据时渲染。

- 文案字典（`web/src/i18n.ts`）
  - 新增键：`message.no_devices`，
    - zh: `未检测到设备`
    - en: `No devices detected`
  - 组件使用 `useT()` 显示该文案。

## 验证
- 后端在 Windows 下无风扇/无 NVIDIA GPU 的情况下，前端仍显示 Fan/GPU 卡片，并在其中显示“未检测到设备”。
- 当设备出现（有数据时），卡片自动显示列表与历史图表。

## 注意
- 保持现有主题与语言切换支持；占位提示也随语言切换。
- 不改动后端逻辑，仅前端渲染层处理空数据占位。