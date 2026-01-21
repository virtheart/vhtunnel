# Admin Dashboard Implementation Plan

We will replace the existing dashboard template with a custom system dashboard for `vhtunnel`.

## 1. Backend Implementation (Console)

We need to aggregate data from Tunnels, Nodes, Users, and Traffic.

### 1.1 Service Layer Updates
*   **`services/traffic_service.go`**:
    *   Add `GetGlobalTrafficTrend()`: Returns 24h traffic trend for the entire system.
    *   Add `GetGlobalTotalTraffic()`: Returns total In/Out traffic for the last 24h.
*   **`services/tunnel_service.go`**:
    *   Add `GetTunnelStats()`: Returns counts for Total, Online, Offline, and breakdown by Type (TCP/UDP/HTTP).
*   **`services/node_service.go`**:
    *   Add `GetNodeStats()`: Returns counts for Total, Online, Offline.
*   **`services/user_service.go`**:
    *   Add `GetUserStats()`: Returns Total user count.

### 1.2 Handler Layer
*   **`handlers/dashboard_handler.go`** (New File):
    *   Create `DashboardHandler`.
    *   Implement `GetAdminStats`: Aggregates data from all services above into a single response.

### 1.3 Router
*   **`router/router.go`**:
    *   Register `GET /api/v1/dashboard/stats` (Protected, Admin only).

## 2. Frontend Implementation (Admin UI)

### 2.1 API Definition
*   **`src/api/dashboard.ts`** (New File):
    *   Define `DashboardStats` interface.
    *   Export `getDashboardStats` function.

### 2.2 Dashboard View
*   **`src/views/dashboard/workbench/index.vue`**:
    *   **Top Cards (Overview)**:
        *   **Tunnels**: Total Count, Online Count, Offline Count.
        *   **Nodes**: Total Count, Online Count.
        *   **Users**: Total Registered Users.
        *   **24h Traffic**: Total Inbound, Total Outbound.
    *   **Main Chart**:
        *   **System Traffic Trend**: Line chart showing global In/Out traffic over the last 24 hours.
    *   **Secondary Section**:
        *   **Tunnel Distribution**: Pie chart showing Tunnels by Type (TCP/UDP/HTTP).
        *   **Node Status List**: Simple list or table of nodes with their status.

## 3. Execution Steps
1.  Implement Backend Services (`Traffic`, `Tunnel`, `Node`, `User`).
2.  Implement `DashboardHandler` and Register Route.
3.  Build Console Binary (`make build-console`).
4.  Implement Frontend API (`dashboard.ts`).
5.  Implement Frontend View (`workbench/index.vue`).
6.  Build Admin UI (`pnpm build`).
