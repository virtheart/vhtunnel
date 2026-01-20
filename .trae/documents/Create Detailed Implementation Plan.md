# VHTunnel 详细实施方案 (V3)

根据您的要求，`demo/frp` 仅作为实现参考，**严禁直接引用或依赖**。我们将基于 FRP 的设计理念，在 `server` 和 `client` 目录中重新实现核心逻辑，确保项目独立性。

## 1. 项目概况与现状

### 1.1 现状分析
- **文档**: `README.md` 和 `AGENTS.md` 定义了清晰的架构和规范。
- **前端**: `admin-ui` (Vue3+TS) 已存在。
- **参考代码**: `demo/frp` 包含完整的 FRP 实现，仅供参考学习。
- **后端代码**:
    - 入口文件 (`cmd/`) 已存在。
    - **关键缺失**: `console` 目录下的核心实现（配置、数据库、模型、路由等）目前缺失，导致无法编译。
    - `server` 和 `client` 目录为空，需要从零实现。

### 1.2 核心原则
1.  **独立实现**: `server` 和 `client` 代码必须完全独立，不得 import `demo/frp` 中的包。
2.  **中文规范**: 所有文档、代码注释、日志输出均使用中文。
3.  **参考移植**: 参考 FRP 的消息协议 (`msg`)、控制流程 (`control`) 和 代理实现 (`proxy`)，将其移植并优化到 `vhtunnel` 的命名空间下。

## 2. 详细实施路线图

### 第一阶段：Console 后端核心重构 (优先级：最高)
**目标**: 重建 `console` 模块，使 `cmd/console` 可运行，提供基础的用户和权限管理 API。
- **任务**:
    1.  **基础架构**: 实现 `console/config` (YAML配置加载) 和 `console/database` (MySQL/Redis 连接池)。
    2.  **数据模型**: 定义 GORM 模型 `console/models` (用户 User, 节点 ServerNode, 规则 ProxyRule)。
    3.  **业务逻辑**: 实现 `console/services` (用户认证、配额管理)。
    4.  **API 接口**: 实现 `console/handlers` 和 `console/router`，集成 JWT 中间件。
    5.  **验证**: 确保 `make build-console` 成功并通过 Swagger 测试接口。

### 第二阶段：通信协议与基础库实现
**目标**: 在不依赖 FRP 代码的前提下，构建 `vhtunnel` 自己的通信基础。
- **任务**:
    1.  **消息定义**: 在 `pkg/msg` 中重新定义通信协议（参考 FRP 协议，但添加 VHTunnel 特有的鉴权字段）。
    2.  **网络工具**: 在 `pkg/utils` 中实现必要的基础网络库（连接复用、心跳处理）。
    3.  **鉴权模块**: 实现 `pkg/auth`，统一处理 Token 验证。

### 第三阶段：Server 服务端核心实现
**目标**: 实现独立的内网穿透服务端。
- **任务**:
    1.  **控制层 (`server/control`)**: 实现服务端控制器，处理客户端连接 (`Login`)。
        - *关键点*: 收到 Login 请求时，调用 Console API 验证用户身份。
    2.  **代理层 (`server/proxy`)**: 实现 HTTP/TCP/UDP 代理监听。
    3.  **资源管理**: 集成 Console 的配额检查，限制用户创建的隧道数量。
    4.  **节点注册**: 服务端启动时自动向 Console 注册自身状态。

### 第四阶段：Client 客户端核心实现
**目标**: 实现独立的内网穿透客户端。
- **任务**:
    1.  **服务层 (`client/service`)**: 实现客户端主逻辑，连接 Server 并保持心跳。
    2.  **配置管理**: 支持从本地文件加载配置，预留远程配置加载接口。
    3.  **代理处理**: 根据配置启动本地服务监听，并与 Server 建立隧道。

### 第五阶段：联调与测试
- **任务**:
    1.  **端到端测试**: Client -> Server -> Target 完整链路测试。
    2.  **文档完善**: 生成 `docs/IMPLEMENTATION_PLAN_DETAILED.md` 和 API 文档。

## 3. 下一步行动

我将创建 `docs/IMPLEMENTATION_PLAN_DETAILED.md` 文档记录上述计划，并立即开始 **第一阶段：Console 后端核心重构**，优先补全缺失的 `console` 代码结构。
