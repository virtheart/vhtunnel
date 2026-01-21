# 优化客户端前端架构 (SPA + Layout + Footer)

为了解决页面刷新不优雅、Header 重复定义以及缺少 Footer 的问题，我们将对客户端前端架构进行轻量级 SPA (单页应用) 改造。

## 1. 后端渲染逻辑重构
### 目标
支持模板继承（Layout + Page）以及 AJAX 局部渲染（只返回 Page 内容）。

### 实现方案
- 修改 `client/web/server.go` 中的 `serveTemplate` 函数。
- 引入 `html/template` 标准库进行模板解析。
- 定义一个新的基础模板 `templates/layout.html`。
- 逻辑判断：
  - 如果请求头包含 `X-SPA: true`，只渲染目标页面模板（HTML 片段）。
  - 否则，渲染 `layout.html` 并将目标页面作为子模板嵌入。

## 2. 前端模板重构
### 创建 Layout
- 新建 `client/web/templates/layout.html`。
- 提取通用的 `<head>` (CSS/JS 引用)。
- 提取通用的 Navbar (Header)。
- **新增 Footer**: 包含版权信息、ICP 备案号、公安备案号。
  - **版权信息**: Copyright © 2026 **VhTunnel 内网穿透** | 贵州云轻软网络科技有限公司 All Rights Reserved.
  - **ICP 备案号**: 黔ICP备2023006153号-2
  - **公安备案号**: 贵公网安备52011502009899号
- 定义内容插槽 `{{ template "content" . }}`。

### 拆分现有页面
- 修改 `dashboard.html`, `tunnels.html`, `tunnel_detail.html` 等。
- 移除重复的 `<html>`, `<head>`, Navbar 等代码。
- 将主要内容包裹在 `{{ define "content" }}...{{ end }}` 中。

## 3. 实现轻量级 SPA 路由
### 原理
不引入庞大的前端框架，通过原生 JS 实现 PJAX (PushState + AJAX) 效果。

### 实现细节 (在 `layout.html` 中)
- **路由劫持**: 监听所有 `a` 标签的点击事件。
- **资源请求**: 点击时通过 `fetch` 请求目标 URL，并附带 `X-SPA: true` 头。
- **内容替换**: 将返回的 HTML 片段替换到 `<main>` 容器中。
- **脚本重载**: 由于 `innerHTML` 插入的 `<script>` 不会自动执行，需要手动解析并重新插入新页面中的 `<script>` 标签，确保 `init()` 和图表初始化逻辑正常运行。
- **历史记录**: 使用 `history.pushState` 更新 URL，处理浏览器后退/前进按钮 (`popstate` 事件)。
- **导航状态**: 自动更新 Navbar 上链接的 `active` 样式。

## 4. Footer 内容
- 样式：置于页面最底部，灰色背景，居中对齐，包含必要的链接和图标。
- 内容：
  - Copyright © 2026 **VhTunnel 内网穿透**
  - 贵州云轻软网络科技有限公司 版权所有
  - 黔ICP备2023006153号-2
  - 贵公网安备52011502009899号

## 验证计划
1.  编译并启动客户端。
2.  访问 `/dashboard`，检查是否包含 Layout 和 Footer。
3.  点击导航栏切换到 `/tunnels`，检查是否无刷新切换（Header 不闪烁）。
4.  检查页面脚本（如图表、按钮事件）在切换后是否依然可用。
