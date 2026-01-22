I have refined the plan to strictly address security concerns, ensuring no unauthorized access or data leakage.

### 1. Secure Concurrency Reporting (Server -> Console)
We will implement a secure channel for servers to report user concurrency.

*   **Security Control**: The new API `POST /api/v1/server/concurrency` will be **strictly authenticated** using the `X-Node-Secret` header. This ensures that only authorized Server Nodes (with the correct secret key) can submit concurrency data. Any unauthorized attempts will be rejected immediately.
*   **Implementation**:
    *   **Server**: Update `ConsoleClient` to include `X-Node-Secret` in the report request (reusing the existing secure pattern).
    *   **Console**: Add middleware/check to validate the secret against the Node ID before processing the data.
    *   **Data Safety**: Only `UserID` (integer) and `Count` (integer) are transmitted. No PII or sensitive user data is included in the payload.

### 2. Secure History Access (Console -> Client)
We will allow users to view node load history to help them choose nodes, while preventing unauthorized access.

*   **Security Control**: The new API `GET /api/v1/nodes/:id/metrics/history` will require a **valid User Bearer Token**. Anonymous access will be denied.
*   **Implementation**:
    *   **Console**: The handler will verify the JWT token to ensure the request comes from a legitimate logged-in user.
    *   **Client Web**: The proxy handler will verify the user's session before forwarding the request to the Console.

### 3. Implementation Steps (Unchanged but Secured)
*   **Server**:
    *   Expose `GetUserCounts` in `ConcurrencyManager`.
    *   Add `reportConcurrencyLoop` in `Server` (running every 5s), sending authenticated reports.
*   **Console**:
    *   Update `ConcurrencyService` to aggregate reports in Redis (`user_concurrency:{userID}` hash).
    *   Add `NodeMetricsHistory` model and record history on authenticated heartbeats.
    *   Add the new secure APIs.
*   **Client**:
    *   Update `node_detail.html` to visualize the history data.

I will proceed with these secure implementations.
