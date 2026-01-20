# HTTP Proxy Implementation Analysis & Plan

## 1. Analysis of FRP vs. Current VHTunnel

### FRP Implementation (Reference)
*   **Architecture**: FRP uses a `VhostHttpMuxer` (Virtual Host Multiplexer).
*   **Mechanism**:
    *   It listens on a **single** HTTP port (e.g., 80) for *all* HTTP proxies.
    *   When a connection comes in, it reads the request to parse the `Host` header.
    *   It matches the `Host` header against registered domains (e.g., `test.net.virtheart.com`) to find the correct proxy.
    *   It forwards the connection to that specific proxy's backend.
*   **Benefit**: Multiple users/proxies can share port 80/443, distinguished by domain name.

### Current VHTunnel Implementation
*   **Current State**: My previous `HTTPProxy` implementation in `server/proxy/http.go` treats HTTP proxies like TCP proxies.
*   **Issue**: It opens a *new exclusive port* (e.g., `remote_port: 6001`) for each HTTP proxy.
*   **User Requirement**: The user wants to use a domain `test.net.virtheart.com` to access the local service.
    *   If we use the TCP-like approach, the user would have to visit `test.net.virtheart.com:6001`.
    *   Ideally (and how FRP usually works), they should visit `test.net.virtheart.com` (port 80) or a common HTTP port (e.g., 8080) shared by all.

## 2. Proposed Changes

To align with standard HTTP proxy behavior (like FRP), we need to refactor the HTTP proxy logic:

1.  **Introduce `VhostMuxer`**:
    *   Create a global multiplexer in `server/vhost/http_muxer.go`.
    *   It will listen on a global HTTP port (configured in `server.yaml`, e.g., 80 or 7001).
    *   It maintains a map: `Domain -> Proxy`.

2.  **Refactor `HTTPProxy`**:
    *   `HTTPProxy.Run()` should **NOT** listen on a new port.
    *   Instead, it should **register** its `CustomDomain` with the global `VhostMuxer`.
    *   When `VhostMuxer` receives a request for that domain, it routes the connection to this `HTTPProxy`.

3.  **Update Server Config**:
    *   Add `vhost_http_port` to `server.yaml`.

4.  **Refactor `Server`**:
    *   Initialize `VhostMuxer` on startup.
    *   Pass `VhostMuxer` to `Control` so created proxies can register themselves.

## 3. Implementation Plan

1.  **Create `server/vhost`**: Implement `HttpMuxer` to handle `Host` header parsing and routing.
2.  **Update `server.yaml`**: Add `vhost_http_port: 80` (or 7001 if 80 is taken).
3.  **Update `Server`**: Start the `HttpMuxer`.
4.  **Refactor `HTTPProxy`**: Remove `net.Listen`, replace with registration logic.
5.  **Update `Control`**: Inject `HttpMuxer` into `HTTPProxy`.
6.  **Redeploy**: Deploy changes to server.
