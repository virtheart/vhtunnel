# VHTunnel 全栈改造计划 (修正版)

根据您的反馈，我们调整了客户端的架构设计，确保 Client 为**单体应用模式**（非前后端分离），并简化了连接流程。

---

## 📅 实施路线图 (Roadmap)

### 第一阶段：Console 核心业务闭环 (管理端)
**目标**：构建云端管理中枢，提供节点与隧道的 API 支持。

1.  **后端开发 (Go)**
    *   **节点管理 (Node)**: 实现服务端节点的增删改查 API。
    *   **隧道管理 (Tunnel)**: 重构模型，关联节点与用户，实现隧道配置的 CRUD API。
    *   **API 适配**: 为 Client 提供专用接口（如 `/api/v1/client/config`），支持根据 Token 拉取该用户的所有隧道配置。

2.  **前端开发 (Admin UI)**
    *   **节点管理页**: 管理员维护 Server 节点列表（IP、端口、密钥）。
    *   **隧道管理页**: 用户/管理员创建和编辑隧道规则（端口映射、协议类型）。

### 第二阶段：Client 客户端 Web 化 (单体应用)
**目标**：实现“即开即用”的嵌入式 Web 管理界面。

1.  **架构设计**
    *   **技术栈**: Go + Gin + `embed` (Go 1.16+ 特性)。
    *   **模式**: 将 HTML/CSS/JS 静态资源编译进 Client 二进制文件，不依赖外部文件。
    *   **配置**: 仅依赖极简配置（如命令行参数或环境变量指定 `CONSOLE_URL`），默认为固定地址。

2.  **功能实现**
    *   **内嵌 Web Server**: 启动时自动监听本地端口（如 54321）。
    *   **登录页**: 
        *   界面：仅包含“账号”、“密码”输入框（Console 地址在启动时固定）。
        *   逻辑：Client 代理请求向 Console 鉴权，获取并存储 JWT Token。
    *   **隧道列表页**:
        *   界面：展示从 Console 同步的隧道列表，提供“启动/停止”开关。
        *   逻辑：Client 内存维护隧道状态，调用底层 Proxy 模块进行连接。

---

## 🛠️ 详细执行步骤 (Step-by-Step)

### Step 1: Console 后端核心业务 (Priority High)
我们将首先完善 Console 的数据模型和接口，这是 Client 运行的基础。
1.  **创建 `models/node.go`**: 定义服务端节点表结构。
2.  **更新 `models/tunnel.go`**: 完善隧道定义，关联 NodeID。
3.  **实现 Handlers**: 编写 `NodeHandler` 和 `TunnelHandler`。
4.  **注册路由**: 在 `router/router.go` 中注册相关 API。

### Step 2: Console 前端页面 (Priority Medium)
1.  **开发节点管理页面**: `views/system/node/index.vue`。
2.  **开发隧道管理页面**: `views/system/tunnel/index.vue`。
3.  **联调**: 确保能在管理端成功创建节点和隧道数据。

### Step 3: Client 改造 (Priority High)
1.  **引入 Gin & Embed**: 改造 `client/main.go`，集成 Web 服务。
2.  **编写 HTML 模板**: 创建 `client/web/templates/` 目录，编写简单的登录和列表 HTML。
3.  **实现交互逻辑**:
    *   `POST /login` -> 调用 Console API -> 保存 Token。
    *   `GET /tunnels` -> 调用 Console API -> 渲染列表。
    *   `POST /tunnel/start` -> 启动本地 Proxy 协程。

我将从 **Step 1: Console 后端核心业务** 开始执行，首先构建稳固的数据基础。