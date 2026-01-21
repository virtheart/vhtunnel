# Implement Traffic Monitoring in Admin UI

We will enhance the Admin UI to include traffic monitoring for both Tunnels and Nodes, as requested.

## 1. API Updates
We need to define the new API endpoints in the frontend to communicate with the backend services we just created.
- **`admin-ui/src/api/tunnel.ts`**: Add `getTunnelLiveTraffic` and `getTunnelHistoryTraffic`.
- **`admin-ui/src/api/node.ts`**: Add `getNodeHistoryTraffic`.

## 2. Tunnel Monitor (New Feature)
We will create a comprehensive monitoring modal for tunnels.
- **New Component**: `admin-ui/src/views/system/tunnel/modules/tunnel-monitor.vue`
  - **Layout**: Full-screen modal with a split view.
  - **Left Side**: Detailed tunnel information (Name, Owner, Node, Endpoints, Status, etc.).
  - **Right Side**: 
    - Top: Real-time traffic chart (updates every 3 seconds).
    - Bottom: 24-hour historical traffic chart.
- **Integration**: Update `admin-ui/src/views/system/tunnel/index.vue` to add a "Monitor" button to the operation column that opens this modal.

## 3. Node Monitor (Enhanced Feature)
We will upgrade the existing "View" functionality for nodes.
- **New Component**: `admin-ui/src/views/system/node/modules/node-monitor.vue`
  - **Layout**: Vertical layout.
  - **Top Section**: Node Details including the sensitive **Secret** (fetched securely).
  - **Bottom Section**: 24-hour historical traffic chart for the node.
- **Integration**: Update `admin-ui/src/views/system/node/index.vue` to use this new component instead of the simple Secret alert box.

## 4. Build & Deploy
- Since this involves the frontend `admin-ui`, we will need to rebuild the static assets.
- **Note**: The `admin-ui` is likely served by Nginx or embedded. If it's a separate build, I will run the build command. (I will check if I need to run `pnpm build` or similar).

**Dependencies**: The project already has `echarts` installed, so we can use it directly for visualizations.
