1、始终使用中文对话，中文注释

2、管理端和客户端用户会自己启动去测试，遇到问题会及时反馈。

3、服务端始终上传最新版本的二进制文件，上传到服务器101.126.33.173的/root/vhtunnel目录下，使用脚本去上传启动。

# VHTunnel Agent Development Guidelines

本文档定义了 VHTunnel 项目的开发规则、架构约束和开发规范，供 AI Agent 和开发者参考。

---

## 1. 项目概述

VHTunnel 是一个商用级内网穿透解决方案，基于 FRP 架构扩展，提供用户权限管理和会员体系。

### 1.1 核心组件

- **Console (管理端)**:
  - **后端**: Go 语言实现，提供用户管理、权限控制、配额管理、服务端节点管理等 API
  - **前端**: admin-ui 实现，基于 Vue3 + TypeScript + Vite，提供可视化管理界面
- **Server (服务端)**: 多节点服务端，处理内网穿透请求
- **Client (客户端)**: 客户端程序，连接到服务端进行内网穿透

### 1.2 与 FRP 的主要差异

| 功能 | FRP | VHTunnel |
|------|-----|----------|
| 用户认证 | Token/OIDC | 账号密码登录 + JWT |
| 会员体系 | 无 | 免费/付费会员 |
| 配额管理 | 无 | 免费10条，付费无限制 |
| 权限控制 | 服务端本地验证 | 管理端统一控制 |
| 多服务端节点 | 单服务端 | 多服务端（管理端管理） |
| 管理界面 | Dashboard | 独立管理端（Console） |

---

## 2. 项目架构

### 2.1 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                      Console (管理端)                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐              │
│  │  用户管理  │  │  权限控制  │  │  配额管理  │              │
│  └──────────┘  └──────────┘  └──────────┘              │
│  ┌──────────────────────────────────────────────┐          │
│  │          服务端节点管理 API                │          │
│  └──────────────────────────────────────────────┘          │
└─────────────────────────────────────────────────────────────┘
                            │
                            │ HTTP API / gRPC
                            ▼
         ┌────────────────────┼────────────────────┐
         │                    │                    │
         ▼                    ▼                    ▼
 ┌──────────────┐    ┌──────────────┐    ┌──────────────┐
 │  Server 1    │    │  Server 2    │    │  Server N    │
 │  (服务端)     │    │  (服务端)     │    │  (服务端)     │
 └──────────────┘    └──────────────┘    └──────────────┘
         │                    │                    │
         └────────────────────┼────────────────────┘
                              │
                              ▼
 ┌─────────────────────────────────────────────────────────────┐
 │                     Client (客户端)                       │
 └─────────────────────────────────────────────────────────────┘
```

### 2.2 目录结构

```
vhtunnel/
├── cmd/                    # 可执行程序入口
│   ├── server/main.go       # 服务端主程序
│   ├── client/main.go       # 客户端主程序
│   └── console/main.go      # 管理端主程序
├── console/                 # 管理端代码
│   ├── config/              # 配置管理
│   ├── models/              # 数据模型
│   ├── handlers/            # HTTP 处理器
│   ├── services/            # 业务逻辑层
│   ├── middleware/          # 中间件
│   ├── database/            # 数据库连接
│   └── router/             # 路由定义
├── admin-ui/                # 管理端前端（Vue3 + TypeScript）
│   ├── src/                 # 源代码
│   ├── public/              # 静态资源
│   ├── dist/                # 构建产物（gitignore）
│   └── package.json         # 依赖配置
├── server/                  # 服务端代码（待开发）
│   ├── control.go           # 控制连接处理
│   ├── proxy/              # 代理实现
│   │   ├── tcp.go
│   │   ├── http.go
│   │   └── udp.go
│   ├── auth.go             # 权限验证
│   └── registry.go          # 代理注册表
├── client/                  # 客户端代码（待开发）
│   ├── service.go           # 客户端服务
│   ├── proxy/              # 代理管理
│   └── cli/                # 命令行界面
├── demo/frp/                # FRP 参考代码（核心参考）
│   ├── pkg/msg/            # 消息协议定义
│   ├── server/             # 服务端实现
│   ├── client/             # 客户端实现
│   └── pkg/                # 公共包
├── config/                  # 配置文件
│   ├── console.yaml         # Console 配置
│   ├── server.yaml          # Server 配置
│   └── client.yaml          # Client 配置
├── docs/                    # 文档
│   ├── IMPLEMENTATION_PLAN.md
│   ├── CONSOLE_STRUCTURE.md
│   └── API_TEST.md
├── scripts/                 # 部署脚本
├── Makefile                 # 构建脚本（不可修改）
├── go.mod                   # Go 模块定义
└── go.sum                   # 依赖锁定
```

### 2.3 Admin UI 前端

VHTunnel 的后台管理前端实现在 `admin-ui` 目录中，基于 Vue3 + TypeScript + Vite 构建。

**技术栈**:
- Vue3 - 前端框架
- TypeScript - 类型安全
- Vite - 构建工具
- Element-Plus - UI 组件库
- Tailwind CSS - 样式框架

**主要功能**:
- 用户登录/注册
- 用户管理
- 代理规则管理
- 服务端节点管理
- 配额和权限管理

**开发规范**:
- 遵循 Vue3 组合式 API (Composition API) 风格
- 使用 TypeScript 进行类型定义
- 使用 ESLint + Prettier 进行代码格式化
- 前端样式和交互相关修改请委托给 `frontend-ui-ux-engineer` agent

**构建命令**:
```bash
cd admin-ui
pnpm install      # 安装依赖
pnpm dev          # 启动开发服务器
pnpm build        # 构建生产版本
```

**注意事项**:
- `admin-ui` 目录已被 `.gitignore` 过滤，避免将 `node_modules`、`dist` 等构建产物提交到版本控制
- 环境配置文件 (`.env`) 包含敏感信息，不要提交
- 自动生成的类型定义文件 (如 `auto-imports.d.ts`) 也被忽略

---

## 3. 编译和构建规则

### 3.1 Makefile 使用规范

**重要**: 未经明确授权，严禁修改 Makefile！

当前 Makefile 定义的目标：

```makefile
make build          # 编译所有组件
make build-server  # 编译服务端
make build-client  # 编译客户端
make build-console # 编译管理端

make run-client    # 运行客户端
make run-console   # 运行管理端
```

### 3.2 编译流程

1. **使用 make 命令编译**:
   ```bash
   make build          # 编译所有组件
   make build-console  # 只编译管理端
   ```

2. **输出目录**: 所有编译后的二进制文件输出到 `bin/` 目录

3. **不要使用 go build 命令**:
   - ❌ 错误: `go build -o bin/console ./cmd/console`
   - ✅ 正确: `make build-console`

### 3.3 Makefile 修改原则

仅在以下情况可以修改 Makefile：
- 项目维护者明确授权
- 需要添加新的编译目标
- 需要修复编译错误

**修改前必须**:
1. 与项目维护者确认
2. 说明修改原因
3. 确保不会影响现有编译目标

---

## 4. 内网穿透业务逻辑开发规范

### 4.1 核心原则

**所有涉及内网穿透的业务逻辑实现，必须参考 demo/frp 项目的代码进行分析，确保实现方式正确。**

### 4.2 必须参考的 FRP 核心模块

#### 消息协议 (`demo/frp/pkg/msg/`)

FRP 使用自定义的消息协议，VHTunnel 必须兼容并扩展：

**核心消息类型**:
```go
// 客户端 → 服务端
TypeLogin        = 'o'  // 客户端登录认证
TypeNewProxy     = 'p'  // 注册新代理
TypeCloseProxy   = 'c'  // 关闭代理
TypeNewWorkConn  = 'w'  // 建立工作连接
TypePing        = 'h'  // 心跳保活

// 服务端 → 客户端
TypeLoginResp     = '1'  // 登录响应（返回 RunID）
TypeNewProxyResp  = '2'  // 代理注册响应
TypeReqWorkConn  = 'r'  // 请求建立工作连接
TypeStartWorkConn = 's'  // 启动工作连接（指明代理）
TypePong         = '4'  // 心跳响应
```

**VHTunnel 扩展的消息**:
```go
// 扩展 Login 消息（添加用户认证）
type VHTLogin struct {
    msg.Login  // 嵌入 FRP 的 Login
    Username string `json:"username"`
    Password string `json:"password"` // 加密密码
    Token    string `json:"token"`    // 从 Console 获取的临时令牌
}

// 扩展 NewProxy 消息（添加权限校验）
type VHTNewProxy struct {
    msg.NewProxy  // 嵌入 FRP 的 NewProxy
    UserID    uint   `json:"user_id"`
    AuthToken string `json:"auth_token"`
}
```

**参考文件**:
- `demo/frp/pkg/msg/msg.go` - 完整的消息定义
- `demo/frp/pkg/msg/handler.go` - 消息处理器

#### 控制连接 (`demo/frp/server/control.go`)

控制连接是 FRP 的核心，负责：
- 接收和分发客户端消息
- 管理代理注册和状态
- 处理心跳保活

**核心流程**:
1. 客户端发送 Login 消息
2. 服务端验证并返回 LoginResp（包含 RunID）
3. 客户端发送 NewProxy 消息注册代理
4. 服务端建立代理映射关系

**VHTunnel 的扩展**:
- Login 时需要调用 Console API 验证用户身份
- NewProxy 时需要检查用户配额和权限
- 每次操作都需要记录到 Console

#### 代理实现 (`demo/frp/server/proxy/`)

FRP 支持多种代理类型：
- TCP Proxy - 基本的 TCP 端口转发
- HTTP/HTTPS Proxy - 支持 HTTP 和 HTTPS
- UDP Proxy - UDP 数据包转发
- STCP (Secure TCP) - 需要预共享密钥
- XTCP (P2P) - 点对点模式
- TCPMux - TCP 端口复用

**VHTunnel 的约束**:
- 必须实现 TCP、HTTP、UDP 代理
- 代理创建前必须通过 Console 权限验证
- 代理状态需要同步到 Console

#### 服务端架构 (`demo/frp/server/service.go`)

FRP 服务端的核心组件：
```go
type Service struct {
    muxer         *mux.Mux            // 多路复用器
    listener      net.Listener           // TCP 监听器
    kcpListener   net.Listener           // KCP 监听器
    quicListener  *quic.Listener        // QUIC 监听器
    ctlManager    *ControlManager       // 控制连接管理器
    // ...
}
```

**VHTunnel 的适配**:
- 添加 Console API 客户端
- 添加权限验证中间件
- 添加配额管理逻辑
- 添加服务端节点同步机制

### 4.3 开发流程

在开发内网穿透功能时，必须遵循以下流程：

1. **分析 FRP 实现**:
   - 阅读相关模块的源码
   - 理解核心流程和数据流
   - 记录关键数据结构和方法

2. **设计 VHTunnel 扩展**:
   - 确定需要扩展的接口
   - 设计与 Console 的交互逻辑
   - 设计权限和配额检查机制

3. **实现和测试**:
   - 先实现基础功能
   - 添加 Console 集成
   - 编写测试用例

4. **验证正确性**:
   - 与 FRP 实现对比
   - 确保消息格式兼容
   - 测试端到端流程

### 4.4 常见错误和注意事项

#### 错误 1: 直接复制 FRP 代码而不扩展

❌ **错误**:
```go
// 直接复制 FRP 的 Login 处理
func (s *Server) handleLogin(login *msg.Login) {
    // 忽略 Console 验证
}
```

✅ **正确**:
```go
// 扩展 Login 处理，添加 Console 验证
func (s *Server) handleLogin(login *VHTLogin) {
    // 1. 验证用户（调用 Console API）
    user, err := s.consoleAPI.Authenticate(login.Username, login.Password)
    if err != nil {
        sendError(conn, "authentication failed")
        return
    }

    // 2. 创建控制会话
    ctl := NewControl(conn, login, user)
    s.ctlManager.Add(ctl.RunID, ctl)
}
```

#### 错误 2: 忽略配额检查

❌ **错误**:
```go
func (s *Server) handleNewProxy(newProxy *msg.NewProxy) {
    // 直接创建代理，不检查配额
    proxy := s.proxyManager.Create(newProxy)
}
```

✅ **正确**:
```go
func (s *Server) handleNewProxy(newProxy *VHTNewProxy) {
    // 1. 检查权限和配额
    quota, err := s.consoleAPI.GetUserQuota(newProxy.UserID)
    if err != nil || quota.Remaining <= 0 {
        sendError(conn, "quota exceeded")
        return
    }

    // 2. 创建代理
    proxy := s.proxyManager.Create(newProxy)

    // 3. 扣减配额
    s.consoleAPI.UpdateUserQuota(newProxy.UserID, -1)
}
```

#### 错误 3: 消息格式不兼容

❌ **错误**:
```go
// 使用完全不同的消息格式
type VHMessage struct {
    Action string `json:"action"`
    Data   interface{} `json:"data"`
}
```

✅ **正确**:
```go
// 嵌入 FRP 消息格式并扩展
type VHTLogin struct {
    msg.Login  // 保持 FRP 兼容
    Username string `json:"username"`
    Password string `json:"password"`
}
```

---

## 5. 架构设计原则

### 5.1 分层架构

VHTunnel 采用分层架构，每层职责清晰：

```
┌─────────────────────────────────────────────────┐
│            Handler Layer (处理层)             │
│   • HTTP 请求处理                        │
│   • 参数校验                              │
│   • 响应构造                              │
└─────────────────────────────────────────────────┘
                    ▼
┌─────────────────────────────────────────────────┐
│           Service Layer (业务层)             │
│   • 业务逻辑                              │
│   • 数据转换                              │
│   • 权限校验                              │
└─────────────────────────────────────────────────┘
                    ▼
┌─────────────────────────────────────────────────┐
│           Data Layer (数据层)               │
│   • 数据库操作                            │
│   • 外部 API 调用                        │
│   • 缓存操作                              │
└─────────────────────────────────────────────────┘
```

### 5.2 依赖注入

所有依赖通过构造函数注入，不使用全局变量：

❌ **错误**:
```go
// 全局变量
var DB *gorm.DB

func (s *UserService) GetUser(id uint) (*User, error) {
    var user User
    DB.First(&user, id)
    return &user, nil
}
```

✅ **正确**:
```go
type UserService struct {
    db *gorm.DB  // 通过构造函数注入
}

func NewUserService(db *gorm.DB) *UserService {
    return &UserService{db: db}
}

func (s *UserService) GetUser(id uint) (*User, error) {
    var user User
    s.db.First(&user, id)
    return &user, nil
}
```

### 5.3 接口抽象

为外部服务定义接口，便于测试和替换：

```go
// Console API 接口
type ConsoleAPI interface {
    Authenticate(username, password string) (*User, error)
    GetUserQuota(userID uint) (*Quota, error)
    UpdateUserQuota(userID uint, delta int) error
    CreateProxyRule(rule *ProxyRule) error
    DeleteProxyRule(id uint) error
}

// 服务端使用的实现
type ConsoleHTTPClient struct {
    client *http.Client
    baseURL string
}
```

### 5.4 错误处理

统一使用自定义错误类型，提供详细的错误信息：

```go
type AppError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

func (e *AppError) Error() string {
    return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Details)
}

// 预定义错误
var (
    ErrInvalidCredentials = &AppError{
        Code:    "AUTH_001",
        Message: "invalid credentials",
    }
    ErrQuotaExceeded = &AppError{
        Code:    "QUOTA_001",
        Message: "quota exceeded",
    }
)
```

---

## 6. 开发规范

### 6.1 代码风格

- 遵循 Go 官方代码规范
- 使用 `gofmt` 格式化代码
- 使用 `golint` 检查代码质量
- 所有公开函数必须有文档注释

### 6.2 注释规范

#### 公开 API 注释

```go
// Register 用户注册
//
// POST /api/v1/auth/register
//
// 请求体:
//   - username: 用户名（3-32字符）
//   - password: 密码（最少6字符）
//   - email: 邮箱（可选）
//
// 返回:
//   - 201: 注册成功，返回用户信息
//   - 400: 请求参数错误或用户名已存在
func (h *UserHandler) Register(c *gin.Context) {
    // ...
}
```

#### 内部函数注释

```go
// checkQuota 检查用户配额
//
// 参数:
//   - userID: 用户 ID
//
// 返回:
//   - bool: 是否有可用配额
//   - int: 剩余配额数量
func (s *UserService) checkQuota(userID uint) (bool, int) {
    // ...
}
```

### 6.3 命名规范

- **包名**: 小写，单数（如 `user`, `auth`）
- **接口**: 以 `er` 结尾（如 `Reader`, `Writer`）
- **实现**: 接口名 + 具体类型（如 `FileReader` 实现 `Reader`）
- **常量**: 驼峰命名（如 `MaxQuota`, `DefaultPort`）
- **私有变量**: 小写开头
- **公开变量**: 大写开头

### 6.4 测试规范

每个服务方法必须有对应的测试：

```go
func TestUserService_Register(t *testing.T) {
    // 准备测试数据
    mockDB := setupMockDB()
    service := NewUserService(mockDB)

    // 测试正常流程
    user, err := service.Register(&RegisterRequest{
        Username: "testuser",
        Password: "password123",
    })
    assert.NoError(t, err)
    assert.NotNil(t, user)
    assert.Equal(t, "testuser", user.Username)

    // 测试重复用户名
    _, err = service.Register(&RegisterRequest{
        Username: "testuser",
        Password: "password456",
    })
    assert.Error(t, err)
}
```

---

## 7. 安全规范

### 7.1 密码安全

- 密码必须使用 bcrypt 加密存储
- 密码不能在日志中输出
- 密码不能在 API 响应中返回

```go
import "golang.org/x/crypto/bcrypt"

// 加密密码
hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// 验证密码
err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
```

### 7.2 认证安全

- 所有 API 必须使用 JWT 认证（除登录和注册外）
- JWT Token 必须有过期时间
- 敏感操作需要二次验证

### 7.3 SQL 注入防护

- 使用参数化查询，不拼接 SQL
- 使用 ORM（GORM）而非原生 SQL

```go
// ❌ 错误：SQL 注入风险
query := fmt.Sprintf("SELECT * FROM users WHERE username = '%s'", username)

// ✅ 正确：使用 ORM
db.Where("username = ?", username).First(&user)
```

---

## 8. 数据库规范

### 8.1 数据模型

- 所有模型必须继承 `gorm.Model` 或包含基础字段
- 表名使用 `TableName()` 方法指定
- 使用 `gorm` tag 定义字段约束

```go
type ProxyRule struct {
    ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
    UserID    uint      `gorm:"not null;index" json:"user_id"`
    Name      string    `gorm:"type:varchar(64);not null;uniqueIndex" json:"name"`
    Type      string    `gorm:"type:varchar(16);not null" json:"type"`
    Status    string    `gorm:"type:varchar(16);default:'active';not null" json:"status"`
    CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
    UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (ProxyRule) TableName() string {
    return "vh_proxy_rules"
}
```

### 8.2 数据库迁移

- 使用 GORM 的 `AutoMigrate` 进行迁移
- 迁移脚本在 `schema.sql` 中定义
- 开发环境可以使用 AutoMigrate，生产环境使用 SQL 脚本

```go
// 初始化时自动迁移
func InitDB(dsn string) error {
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        return err
    }

    // 自动迁移（开发环境）
    db.AutoMigrate(&User{}, &ProxyRule{}, &ServerNode{})

    return nil
}
```

### 8.3 数据库查询优化

- 使用索引优化常用查询
- 使用预加载（Preload）减少查询次数
- 使用分页避免一次查询大量数据

```go
// 使用索引
type User struct {
    Username string `gorm:"uniqueIndex"`  // 用户名加索引
    Email    string `gorm:"uniqueIndex"`  // 邮箱加索引
}

// 使用预加载
db.Preload("ProxyRules").First(&user, userID)

// 使用分页
db.Offset((page-1)*pageSize).Limit(pageSize).Find(&users)
```

---

## 9. API 规范

### 9.1 RESTful API 设计

遵循 RESTful 设计原则：

| 操作 | HTTP 方法 | 路径 | 说明 |
|------|-----------|------|------|
| 创建 | POST | /api/v1/users | 创建用户 |
| 获取列表 | GET | /api/v1/users | 获取用户列表（分页） |
| 获取单个 | GET | /api/v1/users/:id | 获取指定用户 |
| 更新 | PUT | /api/v1/users/:id | 更新用户 |
| 删除 | DELETE | /api/v1/users/:id | 删除用户 |

### 9.2 响应格式

统一使用以下响应格式：

**成功响应**:
```json
{
  "code": 0,
  "msg": "success",
  "data": { ... }
}
```

**错误响应**:
```json
{
  "error": "error message",
  "details": "optional error details"
}
```

### 9.3 HTTP 状态码使用

| 状态码 | 使用场景 |
|--------|---------|
| 200 | 成功（GET、PUT、DELETE） |
| 201 | 创建成功（POST） |
| 400 | 请求参数错误 |
| 401 | 未授权（缺少或无效的 Token） |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器错误 |

---

## 10. 配置管理规范

### 10.1 配置文件格式

使用 YAML 格式，支持多路径查找：

```yaml
# console.yaml
server:
  host: "0.0.0.0"
  port: 8080
  mode: "debug"

database:
  host: "localhost"
  port: 3306
  username: "root"
  password: "password"
  database: "vhtunnel"

redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0
  pool_size: 10

jwt:
  secret: "your-secret-key"
  expire_hours: 24

log:
  level: "info"
  filename: "logs/console.log"
  max_size: 100
  max_backups: 3
  max_age: 30
```

### 10.2 配置加载顺序

配置加载按以下优先级：
1. 当前目录的配置文件
2. 当前目录下的 `config/` 子目录
3. 绝对路径

```go
func Load(configFile string) error {
    possiblePaths := []string{
        configFile,
        filepath.Join("config", configFile),
    }

    for _, path := range possiblePaths {
        if data, err := os.ReadFile(path); err == nil {
            return yaml.Unmarshal(data, &config)
        }
    }
    return fmt.Errorf("config file not found")
}
```

---

## 11. 日志规范

### 11.1 日志级别

| 级别 | 使用场景 |
|-------|---------|
| Debug | 详细的调试信息（开发环境） |
| Info | 一般信息（正常运行信息） |
| Warn | 警告信息（不影响功能但需要注意） |
| Error | 错误信息（功能异常） |

### 11.2 日志格式

统一使用结构化日志：

```go
log.WithFields(log.Fields{
    "user_id": userID,
    "action": "create_proxy",
    "proxy_name": proxyName,
    "result": "success",
}).Info("proxy created successfully")
```

### 11.3 敏感信息处理

- 密码、Token 等敏感信息不能记录到日志
- 使用占位符替代

```go
// ❌ 错误：记录密码
log.Printf("user login: %s, password: %s", username, password)

// ✅ 正确：不记录密码
log.Printf("user login: %s, password: ***", username)
```

---

## 12. 部署规范

### 12.1 环境变量

敏感信息通过环境变量传递：

```bash
# 生产环境
export DB_PASSWORD="secure-password"
export JWT_SECRET="random-secret-key"
export REDIS_PASSWORD="redis-password"

./bin/console
```

### 12.2 配置文件分离

不同环境使用不同配置文件：

```
config/
├── console-dev.yaml      # 开发环境
├── console-test.yaml     # 测试环境
└── console-prod.yaml     # 生产环境
```

### 12.3 Docker 部署

创建 Dockerfile 时遵循最佳实践：

```dockerfile
# 多阶段构建
FROM golang:1.25.5-alpine AS builder

WORKDIR /app
COPY . .
RUN make build-console

# 最终镜像
FROM alpine:latest
COPY --from=builder /app/bin/console /app/console
EXPOSE 8080
CMD ["/app/console"]
```

---

## 13. 版本控制规范

### 13.1 分支策略

- `main`: 主分支，稳定版本
- `develop`: 开发分支
- `feature/*`: 功能分支
- `bugfix/*`: 修复分支

### 13.2 提交信息规范

```
<type>(<scope>): <subject>

<body>

<footer>
```

**类型**:
- feat: 新功能
- fix: 修复 bug
- docs: 文档更新
- style: 代码格式调整
- refactor: 重构
- test: 测试相关
- chore: 构建/工具相关

**示例**:
```
feat(console): add user registration API

- Implement user registration endpoint
- Add password bcrypt encryption
- Add email validation

Closes #123
```

---

## 14. 附录

### 14.1 常用命令

```bash
# 编译
make build

# 运行
make run-console

# 格式化代码
gofmt -w .

# 检查代码质量
golangci-lint run

# 运行测试
go test ./...

# 查看依赖
go mod graph
```

### 14.2 参考资源

- **项目文档**:
  - `docs/IMPLEMENTATION_PLAN.md` - 实施计划
  - `docs/CONSOLE_STRUCTURE.md` - Console 结构
  - `docs/API_TEST.md` - API 测试

- **FRP 参考代码** (`demo/frp/`):
  - `pkg/msg/msg.go` - 消息协议
  - `server/service.go` - 服务端架构
  - `server/control.go` - 控制连接
  - `server/proxy/` - 代理实现

- **官方文档**:
  - Go 官方文档: https://golang.org/doc/
  - GORM 文档: https://gorm.io/docs/
  - Gin 文档: https://gin-gonic.com/docs/

### 14.3 重要提醒

⚠️ **关键提醒**:

1. **编译必须使用 Makefile**，严禁使用 `go build` 命令
2. **内网穿透逻辑必须参考 FRP**，确保实现正确性
3. **修改 Makefile 前必须获得明确授权**
4. **所有代码必须通过 Lint 检查**后才能提交
5. **敏感信息严禁提交到版本控制**
6. **admin-ui 前端开发请委托给 `frontend-ui-ux-engineer` agent 处理样式和交互**

---

**文档版本**: v1.0
**最后更新**: 2026-01-21
