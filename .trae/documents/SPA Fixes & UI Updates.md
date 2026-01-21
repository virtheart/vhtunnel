# Client Frontend SPA Fixes & Enhancements

## 1. SPA Navigation & Functional Fixes
- **Tunnel List Visibility**: 
  - Refactored `tunnels.html` to expose interaction functions (`showCreateModal`, `createTunnel`, etc.) to the global `window` object. This ensures `onclick` handlers work correctly even after SPA navigation re-executes scripts.
  - Removed brittle `querySelector` event binding which was failing when navigating between pages.
  - Added logging to `init()` to verify execution.
- **Double Loading / Flash Issues**:
  - Removed `animate-enter` classes from `profile.html` top-level containers. This eliminates the "page reloads/flashes" visual effect where content would fade in, data would load, and potentially trigger another animation or layout shift.
  - Verified `membership.html` structure to ensure stability.
- **Compilation Fixes**:
  - Verified `client/web/server.go` correctly passes the `useLayout` parameter (3 arguments) to `serveTemplate`.
  - Successfully built the client (`make build-client`).

## 2. Footer Updates
- **Content**: 
  - Removed "项目名称：" prefix, now displaying just "VhTunnel 内网穿透".
  - Changed "备案号" to "ICP备案号".
  - Added "公安备案" icon and link.
- **Implementation**:
  - Created `client/web/static/img` directory.
  - Downloaded the required police filing icon (`beian.png`).
  - Updated `client/web/assets.go` to embed the `static` directory.
  - Updated `client/web/server.go` to serve static files under `/static/`.
  - Updated `layout.html` footer section.

## 3. Next Steps
- Please run the updated client binary.
- Verify that navigating to "Tunnel List" from other pages now correctly displays the list.
- Verify that "Profile" page loads smoothly without flashing/double-loading.
- Check the Footer for the correct text and icon.