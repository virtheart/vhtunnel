# Client Retry Logic Implementation

## Changes Implemented
1.  **Refactored `Service.Run`**:
    *   Moved the core logic (connect, register, loop) into a new method `runOnce()`.
    *   `Run()` now contains an infinite loop that calls `runOnce()`.
    *   Added a 5-second sleep interval between retries (`time.Sleep(5 * time.Second)`).
    *   Added error logging to capture connection failures.
2.  **Resource Management**:
    *   Added `defer s.conn.Close()` in `runOnce` to ensure the connection is cleaned up on failure before retrying.

## Verification
*   **Build**: `make build-client` passed successfully.
*   **Expected Behavior**: When you run `make run-client` now, if the server is unreachable, it will print `Client error: ...` followed by `Reconnecting in 5 seconds...` and keep trying, instead of exiting immediately.

## Next Steps
*   You can now run `make run-client` again. Even if the server is down or unreachable, the client will stay alive and reconnect automatically.
