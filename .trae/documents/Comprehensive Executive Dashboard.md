# Comprehensive Executive Dashboard Plan

We will transform the current technical dashboard into a full-fledged **Executive Dashboard** that covers **Business (Financial)**, **User Growth**, and **Technical Operations**.

## 1. Backend Implementation (Console)

We need to extract business intelligence from the `Order`, `User`, and `Membership` tables.

### 1.1 `OrderService` Enhancements (Financials)
*   **`GetRevenueTrend(days int)`**: Returns daily revenue (sum of paid orders) for the last `N` days.
*   **`GetOrderStats()`**: Returns a summary of order statuses (Total, Paid, Pending, Conversion Rate).
*   **`GetPlanDistribution()`**: Returns the count of active subscriptions per Plan (e.g., Free: 100, Pro: 20).

### 1.2 `UserService` Enhancements (Growth)
*   **`GetUserTrend(days int)`**: Returns daily new user registrations for the last `N` days.

### 1.3 `DashboardHandler` Update
*   Aggregate the new financial and growth data into the `GetAdminStats` response.

## 2. Frontend Implementation (Admin UI)

We will adopt a **"Command Center"** layout with 4 logical sections.

### 2.1 API Update (`api/dashboard.ts`)
*   Add `finance` section: `revenue_trend`, `order_stats`, `plan_distribution`.
*   Add `user_growth` section: `trend` (dates + counts).

### 2.2 New Visualization Components
*   **`RevenueChart.vue`**: Bar chart showing daily revenue.
*   **`UserGrowthChart.vue`**: Smooth area chart showing user signups.
*   **`PlanPie.vue`**: Donut chart showing membership plan distribution.
*   **`OrderStatCard.vue`**: Special card for order conversion metrics.

### 2.3 Dashboard Layout Redesign (`index.vue`)

**Section 1: Vital Signs (Top Row)**
*   **Revenue Today**: (Value + Day-over-Day Growth)
*   **New Users Today**: (Value + Trend)
*   **Active Tunnels**: (Technical Health)
*   **Online Nodes**: (Infrastructure Health)

**Section 2: Trends (Middle Row)**
*   **Left (50%)**: **Revenue Trend (7 Days)** - Bar Chart.
*   **Right (50%)**: **User Growth Trend (7 Days)** - Area Chart.

**Section 3: Deep Dive (Bottom Row)**
*   **Left (33%)**: **Traffic Trend** (Technical).
*   **Middle (33%)**: **Plan Distribution** (Business).
*   **Right (33%)**: **Protocol Distribution** (Technical).

**Section 4: Rankings & Lists (Footer)**
*   **Top Users / Tunnels** (Tabs).
*   **Node Load Ranking**.

## 3. Execution Steps
1.  **Backend**: Implement aggregation methods in `OrderService` & `UserService`.
2.  **Backend**: Update `DashboardHandler`.
3.  **Frontend**: Create new Chart components (`RevenueChart`, `UserGrowthChart`, `PlanPie`).
4.  **Frontend**: Rebuild `index.vue` with the new comprehensive layout.
