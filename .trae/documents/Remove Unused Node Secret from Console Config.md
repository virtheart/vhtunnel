I will remove the unused `node_secret` configuration from the Console component to clean up the codebase and avoid confusion.

### 1. Code Cleanup (`console/config/config.go`)
*   Remove the `NodeSecret` field from the `ServerConfig` struct.

### 2. Configuration Cleanup
*   Remove the `node_secret` field from `config/console.yaml`.
*   Remove the `node_secret` field from `config/console.example.yaml`.

This aligns the configuration with the actual implementation, which uses per-node secrets stored in the database.