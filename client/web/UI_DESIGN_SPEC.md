# VHTunnel Client Web UI 设计规范（参考 admin-ui）

## 配色（亮色）
- 主色（Primary）：#5D87FF
- 主色 Hover：#1D84FF
- 强调色（Accent）：#B48DF3
- 页面背景：#FAFBFC
- 卡片背景：#FFFFFF
- 边框：#E2E8EE
- 文字主色：#1F2937
- 次级文字：#64748B
- 成功：#13DEB9
- 危险：#FF4D4F

## 字体
- 不引入外部字体，使用系统字体栈：ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, Arial

## 布局与间距（8px 网格）
- 间距仅使用 8px 的倍数：8 / 16 / 24 / 32 / 40 / 48
- 页面主容器：左右 padding 16px（移动端）/ 24px（桌面）
- 卡片间距：24px（gap-6）

## 组件规范
### 按钮
- 主按钮：主色纯色背景、圆角 12px、轻阴影
- 次按钮：白底 + 边框，hover 时变为主色轻背景
- 禁用态：透明度降低 + 禁止交互

### 输入框
- 背景：白色或轻灰（#F8FAFC 近似）
- 边框：#E2E8EE
- Focus：主色边框 + 3px 主色阴影（rgba(93, 135, 255, 0.18)）

### 卡片（Dashboard）
- 白底卡片 + 轻阴影，hover 时轻微上浮 2-4px
- 状态：使用点状指示（运行：#13DEB9 / 停止：灰色）

### 弹窗（Modal）
- 背景遮罩：深色半透明 + blur
- 面板：白底圆角 16px，入场使用 scale+fade 过渡

## 动效（60fps 优先）
- 页面载入：内容块自下而上淡入（y: 20 → 0，opacity: 0 → 1）
- 操作反馈：Toast 右侧滑入 + 自动消失
- 卡片 hover：CSS transition（避免过多 JS 动画）
