## 方案概述
- 采用轻量级前端本地化方案，不引入外部库；通过全局状态与字典映射实现中英文切换。

## 改动点
- 状态管理（`web/src/store/hardwareStore.ts`）
  - 新增 `language: 'zh' | 'en'` 与 `setLanguage(lang)`。
- 文本字典与钩子（新增 `web/src/i18n.ts`）
  - 定义中英文字典；提供 `useT()` 返回 `t(key)` 用于组件文案。
- 设置界面（`web/src/components/SettingsModal.tsx`）
  - 新增“Language/语言”选择；保存时调用 `setLanguage`。
- 组件文案接入 i18n
  - `Header.tsx`：标题、副标题、连接状态文案使用 `t(key)`。
  - `CPUWidget.tsx`、`MemoryWidget.tsx`、`DiskWidget.tsx`、`NetworkWidget.tsx`、`GPUWidget.tsx`、`FanWidget.tsx`：标题与标签（如 Temperature、Frequency、Read/Write/Download/Upload/Temp）接入 `t(key)`。

## 验证
- `cd web && npm install && npm run dev`
- 在设置中切换语言为中文/英文，观察所有上述文案切换；配合已修复的主题切换共同验证显示效果。

## 注意
- 保持后端不变，仅前端渲染文本国际化；未来可按需扩展更多文案键。