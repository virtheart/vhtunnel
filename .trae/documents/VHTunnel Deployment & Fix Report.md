# Deployment and Debugging Plan

## Issue Resolution Summary
1.  **Port Conflict (Question 1)**:
    *   **Root Cause**: `pkill -f` was unreliable in stopping previous processes, leaving ports 7000 (Server) and 8080 (Console) occupied.
    *   **Fix**: Updated `deploy_server.sh` to use `lsof -t -i :PORT | xargs kill -9` for precise port-based killing.
2.  **Logic Errors (Question 2)**:
    *   **Console 404 Error**: Missing `NodeHandler` and route `/api/v1/nodes/register`.
        *   **Fix**: Implemented `console/handlers/node_handler.go` and registered the route in `router.go`.
    *   **Connection Refused**: Caused by Console process not running (due to port conflict) or misconfiguration.
        *   **Fix**: Resolved port conflict, ensuring Console starts successfully.

## Verification Status
*   **Deployment**: Successful. Script runs to completion without hanging.
*   **Console**: Running on port 8080.
*   **Server**: Running on port 7000.
*   **Integration**: Server logs show `Node registered successfully`, confirming Server <-> Console communication is working.

## Next Steps for User
1.  **Client Testing**:
    *   Configure `config/client.yaml` on your local machine.
    *   Run `make run-client` locally.
    *   Check if Client connects to Server (101.126.33.173:7000) successfully.
2.  **Console Access**:
    *   Access `http://101.126.33.173:8080/swagger/index.html` (if security group allows) to view APIs.
    *   Or use the provided `AuthHandler` APIs to register/login users.