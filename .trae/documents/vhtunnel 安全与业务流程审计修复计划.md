## 现状结论（基于代码）
- 你说的 role=admin/user 的确存在：JWT 中包含 role，并在中间件里写入 gin context（见 [jwt.go](file:///home/virtheart/GoProjects/src/vhtunnel/console/middleware/jwt.go#L95-L132)）。
- 但目前除少数地方外，几乎没有“强制 role 校验”的代码：全仓仅 [tunnel_handler.go](file:///home/virtheart/GoProjects/src/vhtunnel/console/handlers/tunnel_handler.go#L50-L56) 用 role 决定是否能看全部隧道；用户管理/节点管理并未检查 role（路由层也没有）。

## 修复目标（不含 admin-ui）
- Console：真正落地 RBAC（admin 才能用户管理/节点管理/敏感接口），并统一/强化节点鉴权。
- Server：减少敏感日志暴露，补齐 TODO 造成的资源风险。
- Client：减少凭据驻留风险，梳理 token/状态同步链路，避免“逻辑上登录成功但底层鉴权失败”。

## 具体改动计划
### 1) Console：补齐 RBAC（P0）
- 新增一个 `RequireAdmin()` 中间件（读取 `c.GetString("role")`），非 admin 直接 403。
- 在路由层按业务分组挂载：
  - `/users/*` 全部 admin-only（List/Get/Update/Delete）。
  - `/nodes/*` 管理接口 admin-only：`/nodes` 列表、`/nodes/add`、`/nodes/:id/secret`、`/nodes/:id` 更新/删除。
  - `GET /nodes/available` 是否对普通用户开放：保持现状（通常允许普通用户创建隧道时选节点）。
  - `/tunnels`：保持“普通用户只能改自己的”逻辑，同时确保 admin 才能看全量（现在已做到）。

### 2) Console：统一并强制节点鉴权（P0）
- 统一使用 `X-Node-Secret`，并要求：
  - `POST /auth/verify` 必须带 `X-Node-Secret` 且能在节点表中查到（现在只是读 `X-Node-Token` 且不校验）。
  - `POST /tunnels/:id/status`、`POST /tunnels/check_permission` 必须带 `X-Node-Secret` 且校验通过（我们已把这两个接口改成用 secret 校验，但会继续做一致性收尾，比如错误码与响应格式）。
  - `POST /nodes/connect`、`POST /nodes/heartbeat` 继续只走 `X-Node-Secret`（并移除 query 传 secret 的兼容分支）。

### 3) Console：节点 Secret 生成改为强随机（P1）
- 将 `ns_ + time.Now().UnixNano()` 改为 `crypto/rand` 生成足够长度的随机字节并编码（hex/base32），避免可预测。

### 4) Console：Swagger 暴露策略（P1）
- 提供两种模式（按你的部署偏好二选一）：
  - 仅在 `debug/dev` 环境开启 `/swagger/*any`；生产直接不注册路由。
  - 或者给 swagger 路由加 admin-only。

### 5) 配置与密钥治理（P1）
- 清理仓库内“真实可用”的敏感配置：
  - `config/console.yaml`、`config/server.yaml`、`config/client.yaml` 改为示例占位（例如 `CHANGE_ME`），并支持从环境变量覆盖（DB 密码、JWT secret、节点 secret）。
  - 代码侧：config loader 增加 env override（保持兼容 YAML）。

### 6) Server：敏感日志收敛（P1）
- 移除 server 对 token 前缀的打印；只保留 runID/来源 IP/成功失败。

### 7) Server：处理唯一 TODO（P2）
- 为 `GetWorkConn` 增加超时与清理逻辑（避免 goroutine/连接永久阻塞导致资源耗尽）。

### 8) Client：凭据驻留与状态同步一致性（P2）
- 将 client-web 的 `UserConfig` 不再保存明文密码（仅保存 token/必要信息）。
- 统一 token 来源：所有启动隧道入口只从 `Token` 注入到连接层，避免再出现“UI 登录成功但底层 Invalid token”。

## 验证方式
- Console：
  - 用 user 账号访问 `/api/v1/users`、`/api/v1/nodes/add`、`/api/v1/nodes/:id/secret` 应返回 403。
  - 节点/隧道上报接口不带 `X-Node-Secret` 应 401，带正确 secret 正常。
- Server：
  - 连续压测 work conn 请求，不应出现 goroutine 堆积；超时可控。
- Client：
  - UI 登录后启动隧道不再出现 `Invalid token`；`is_online` 能随 proxy 起停更新。

## 交付物
- 一组 RBAC 中间件 + 路由分组调整。
- 节点鉴权统一（X-Node-Secret）与兼容性清理。
- 强随机 secret、配置治理、日志收敛、TODO 修复。

如果你确认这个计划，我会按上述顺序开始逐项落地代码修改与远端脚本部署（console/server），并给出每一步的验证结果。