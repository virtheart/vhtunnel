# Implement Node Detail Page & Node Traffic Statistics

To fulfill the request of showing a Node Detail page with 24-hour total traffic, we need to modify both the **Console (Backend)** and **Client (Frontend)**.

## 1. Console (Backend) Updates
We need to add a new API endpoint to retrieve the aggregated traffic history for a specific node (sum of all tunnels on that node).

- **Service Layer (`console/services/traffic_service.go`)**:
  - Add `GetNodeTrafficTrend(nodeID uint)` method.
  - Logic: Find all tunnels belonging to the node -> Query `vh_traffic_hourly` -> Sum `bytes_in` and `bytes_out` grouped by hour.
- **Handler Layer (`console/handlers/traffic_handler.go`)**:
  - Add `GetNodeHistory` handler to expose the service method.
- **Router (`console/router/router.go`)**:
  - Register `GET /nodes/:id/traffic/history` in the `protected` group (accessible to authenticated users).

## 2. Client (Frontend) Updates
We need to create the UI and proxy the new API.

- **Server (`client/web/server.go`)**:
  - Add Route `GET /node/detail` -> Renders `node_detail.html`.
  - Add API `GET /api/node/:id` -> Proxies to Console `/api/v1/nodes/available` and filters by ID (reusing existing API to avoid exposing Admin APIs).
  - Add API `GET /api/node/:id/traffic/history` -> Proxies to the new Console API `/api/v1/nodes/:id/traffic/history`.
- **Templates**:
  - **New** `node_detail.html`:
    - Layout similar to Tunnel Detail (Info Section + 24h Traffic Chart).
    - Uses ECharts for visualization (Inbound/Outbound).
  - **Update** `nodes.html`:
    - Make node cards clickable (link to `/node/detail?id=...`).
    - Add hover effects (`cursor-pointer`).

## 3. Build & Deploy
- Run `make build-console` to update the backend binary.
- Run `make build-client` to update the client binary.
- **Note**: Since the Console runs on a remote server (`101.126.33.173`), you will need to upload the new `console` binary and restart it for the traffic data to appear. The client changes will work immediately for the UI, but the chart will be empty until the backend is updated.
