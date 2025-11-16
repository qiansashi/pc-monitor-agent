## 目标
- 让磁盘组件在浅色主题下显示浅色样式，在深色主题下显示深色样式，避免硬编码深色类。

## 改动点
- `web/src/components/DiskWidget.tsx`
  - 外层容器改为 `bg-white dark:bg-gray-800`，并添加 `border border-gray-200 dark:border-gray-700`。
  - 标题与文本颜色改为双态：`text-gray-900 dark:text-white`、`text-gray-600 dark:text-gray-400`。
  - 内部卡片边框改为双态：`border-gray-200 dark:border-gray-700`。
  - 进度条轨道改为双态：`bg-gray-200 dark:bg-gray-700`。

## 验证
- 切换设置中的主题，观察 DiskWidget 在浅色主题下背景与文字为浅色，深色主题下为暗色。