# VHTunnel

商用级内网穿透解决方案

## 项目简介

VHTunnel 是一个高性能、安全可靠的内网穿透服务系统，支持多类型协议穿透，提供完善的用户权限管理和会员体系，适用于企业级商用场景。

## 核心功能

- **多协议支持**：支持 HTTP、TCP、UDP 等多种协议的内网穿透
- **权限管理**：管理端统一控制服务端节点，客户端连接需通过权限校验
- **会员体系**：
  - 免费用户：支持创建 10 条内网穿透规则
  - 会员用户：无限制创建穿透规则
- **多连接支持**：单个客户端可同时建立多个内网穿透连接
- **节点管理**：管理端可动态管理和分配服务端节点

## 目录结构

```
vhtunnel/
├── cmd/              # 各组件启动入口
│   ├── client/       # 客户端主程序
│   ├── server/       # 服务端主程序
│   └── console/      # 管理端主程序
├── console/          # 管理端代码
│   ├── config/       # 配置管理
│   ├── models/       # 数据模型
│   ├── handlers/     # HTTP 处理器
│   ├── services/     # 业务逻辑
│   ├── middleware/   # 中间件
│   ├── database/     # 数据库连接
│   └── router/       # 路由定义
├── server/           # 服务端代码
├── client/           # 客户端代码
├── config/           # 配置文件
│   └── console.yaml # 管理端配置
├── demo/             # 参考代码（基于 frp 项目）
├── bin/              # 编译输出目录
├── docs/             # 文档
└── scripts/          # 脚本工具
```

## 快速开始

### 环境要求

- Go 1.25.5+
- MySQL 8.0+
- Redis 6.0+

### 初始化数据库

```bash
# 导入数据库 schema
mysql -uroot -p123456 < schema.sql
```

### 编译

```bash
# 编译所有组件
make build

# 单独编译
make build-server   # 编译服务端
make build-client   # 编译客户端
make build-console  # 编译管理端
```

### 启动 Console

```bash
# 修改配置文件
vim config/console.yaml

# 启动服务
./bin/console
```

Console 默认运行在 http://localhost:8080

### API 文档

详见 [docs/API_TEST.md](docs/API_TEST.md)

## 测试账号

| 账号 | 密码 | 角色 | 会员类型 | 配额 |
|------|------|------|----------|------|
| admin | admin123 | admin | premium | 无限制 |
| test | test123 | user | free | 10条 |

## 开发状态

- [x] Console 基础框架
- [x] 用户认证（注册/登录）
- [x] 用户管理 CRUD
- [ ] 服务端节点管理
- [ ] 代理规则管理
- [ ] Server 核心功能
- [ ] Client 核心功能

## 许可证

商用项目，保留所有权利
