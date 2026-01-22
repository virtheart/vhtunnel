# Implementation Plan - Add CORS Configuration Support

We will implement CORS (Cross-Origin Resource Sharing) support for the Console API, fully configurable via `console.yaml`.

## 1. Configuration Structure

We will add a new `CORSConfig` struct to `console/config/config.go` and include it in the global `Config` struct.

```go
type Config struct {
    // ... existing fields
    CORS CORSConfig `yaml:"cors"`
}

type CORSConfig struct {
    Enable           bool     `yaml:"enable"`
    AllowOrigins     []string `yaml:"allow_origins"`
    AllowMethods     []string `yaml:"allow_methods"`
    AllowHeaders     []string `yaml:"allow_headers"`
    ExposeHeaders    []string `yaml:"expose_headers"`
    AllowCredentials bool     `yaml:"allow_credentials"`
    MaxAge           int      `yaml:"max_age"` // in seconds
}
```

## 2. Middleware Implementation

We will create a new middleware file `console/middleware/cors.go`. This middleware will:
1. Check if CORS is enabled in the config.
2. Use the official `github.com/gin-contrib/cors` library (or implement manually if prefered, but library is safer) to handle CORS headers based on the configuration.
   - *Note*: Since we want to avoid adding new external dependencies if possible, we can implement a lightweight wrapper using `gin.HandlerFunc` that sets the headers manually based on config, which is standard practice for custom internal frameworks.

**Implementation Logic:**
- If `Enable` is false, call `c.Next()` directly.
- Set `Access-Control-Allow-Origin` based on `AllowOrigins`.
- Set `Access-Control-Allow-Methods`.
- Set `Access-Control-Allow-Headers`.
- Handle `OPTIONS` requests by aborting with 204 status.

## 3. Router Integration

We will modify `console/router/router.go` to apply the CORS middleware globally to the Gin engine, **before** any other routes or middlewares.

```go
engine := gin.Default()
// Apply CORS middleware globally
engine.Use(middleware.CORS()) 
```

## 4. Configuration File Update

We will update `config/console.yaml` to include the default CORS settings.

```yaml
# CORS Configuration
cors:
  enable: true
  allow_origins:
    - "*"
  allow_methods:
    - "GET"
    - "POST"
    - "PUT"
    - "PATCH"
    - "DELETE"
    - "HEAD"
    - "OPTIONS"
  allow_headers:
    - "Origin"
    - "Content-Length"
    - "Content-Type"
    - "Authorization"
  expose_headers:
    - "Content-Length"
  allow_credentials: true
  max_age: 43200 # 12 hours
```

## 5. Verification

- Verify that the application compiles.
- (Self-Check) Ensure the middleware correctly handles preflight `OPTIONS` requests.

## Execution Steps

1.  **Modify `console/config/config.go`**: Add `CORSConfig` struct.
2.  **Create `console/middleware/cors.go`**: Implement the CORS middleware logic.
3.  **Modify `console/router/router.go`**: Register the middleware.
4.  **Update `config/console.yaml`**: Add example configuration.
