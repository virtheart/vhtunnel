# Rich Admin Dashboard Enhancement Plan

To address the feedback that the dashboard is "too simple" and "lacks content," we will implement a comprehensive, data-rich dashboard.

## 1. Backend Enhancements (Console)

We need deeper analytics and more granular data.

### 1.1 `TrafficService` Enhancements
*   **`GetTrafficStatsComparison()`**: Returns Today's Total Traffic vs. Yesterday's Total Traffic (for calculating growth %).
*   **`GetTopTunnels(limit int)`**: Returns top `N` tunnels by traffic volume (In+Out) in the last 24h.
*   **`GetTopUsers(limit int)`**: Returns top `N` users by traffic volume (In+Out) in the last 24h.
*   **`GetProtocolTrafficStats()`**: Returns traffic volume breakdown by Protocol (TCP/UDP/HTTP) (requires joining `TrafficHourly` with `Tunnel`).

### 1.2 `UserService` Enhancements
*   **`GetUserGrowth()`**: Returns "New Users Today" count and "Total Users" count.

### 1.3 `NodeService` Enhancements
*   **`GetNodeLoadRanking()`**: Returns nodes sorted by "Online Tunnel Count" or "Connection Count".

### 1.4 `DashboardHandler` Update
*   Update `GetAdminStats` to include all the new data points above.

## 2. Frontend Enhancements (Admin UI)

We will redesign the dashboard layout to be more professional and information-dense.

### 2.1 API Update
*   Update `DashboardStats` interface in `api/dashboard.ts` to include:
    *   `traffic_comparison`: { today: number, yesterday: number, growth: number }
    *   `top_tunnels`: Array<{ name: string, traffic: number, user: string }>
    *   `top_users`: Array<{ username: string, traffic: number }>
    *   `protocol_traffic`: { tcp: number, udp: number, http: number }
    *   `user_growth`: { new_today: number, total: number }
    *   `node_rank`: Array<{ name: string, tunnel_count: number, status: string }>

### 2.2 New Components (`views/dashboard/console/modules/`)
*   **`TopRanking.vue`**: A reusable component for "Top Tunnels" and "Top Users" ranking lists (Bar charts or List view).
*   **`ProtocolPie.vue`**: A Pie chart showing traffic distribution by protocol (TCP/UDP/HTTP).
*   **`NodeRank.vue`**: A table showing Node Load Ranking.

### 2.3 Layout Redesign (`index.vue`)
*   **Row 1: Key Metrics Cards (Enhanced)**
    *   **Total Traffic**: Show value + **Growth %** (vs Yesterday).
    *   **Active Tunnels**: Show active count.
    *   **Online Nodes**: Show online/total.
    *   **Users**: Show Total + **New Today**.
*   **Row 2: Traffic Intelligence**
    *   **Left (66%)**: **Global Traffic Trend** (Line Chart - Existing).
    *   **Right (33%)**: **Traffic by Protocol** (Pie Chart - New).
*   **Row 3: Top Consumers**
    *   **Left (50%)**: **Top 5 Tunnels** (Bar Chart).
    *   **Right (50%)**: **Top 5 Users** (Bar Chart).
*   **Row 4: Infrastructure**
    *   **Full Width**: **Node Load Ranking** (Table).

## 3. Execution Steps
1.  **Backend**: Implement new service methods in `TrafficService`, `UserService`, `NodeService`.
2.  **Backend**: Update `DashboardHandler`.
3.  **Backend**: Build Console.
4.  **Frontend**: Update `api/dashboard.ts`.
5.  **Frontend**: Create `TopRanking.vue`, `ProtocolPie.vue`, `NodeRank.vue`.
6.  **Frontend**: Update `card-list.vue` to support growth display.
7.  **Frontend**: Reassemble `index.vue` with new layout.
8.  **Frontend**: Build Admin UI.
