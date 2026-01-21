package middleware

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"github.com/gin-gonic/gin"
)

func OperationLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		requestID := strings.TrimSpace(c.GetHeader("X-Request-ID"))
		if requestID == "" {
			requestID = newRequestID()
			c.Request.Header.Set("X-Request-ID", requestID)
		}
		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Set("requestID", requestID)

		var bodyBytes []byte
		ct := c.Request.Header.Get("Content-Type")
		if strings.Contains(ct, "application/json") && c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(io.LimitReader(c.Request.Body, 64*1024))
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		c.Next()

		userIDVal, ok := c.Get("userID")
		if !ok {
			return
		}
		userID := userIDVal.(uint)
		username := c.GetString("username")
		role := c.GetString("role")

		latencyMs := time.Since(start).Milliseconds()
		paramsJSON := buildParamsJSON(c, bodyBytes)

		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}

		if role == "admin" {
			_ = database.DB.Create(&models.AdminOperationLog{
				AdminID:       userID,
				AdminUsername: username,
				Method:        c.Request.Method,
				Path:          c.Request.URL.Path,
				Route:         route,
				StatusCode:    c.Writer.Status(),
				LatencyMs:     latencyMs,
				RequestID:     requestID,
				IP:            c.ClientIP(),
				UserAgent:     c.GetHeader("User-Agent"),
				ParamsJSON:    paramsJSON,
			}).Error
			return
		}

		_ = database.DB.Create(&models.UserOperationLog{
			UserID:     userID,
			Username:   username,
			Method:     c.Request.Method,
			Path:       c.Request.URL.Path,
			Route:      route,
			StatusCode: c.Writer.Status(),
			LatencyMs:  latencyMs,
			RequestID:  requestID,
			IP:         c.ClientIP(),
			UserAgent:  c.GetHeader("User-Agent"),
			ParamsJSON: paramsJSON,
		}).Error
	}
}

func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func buildParamsJSON(c *gin.Context, body []byte) string {
	payload := map[string]interface{}{}

	if len(c.Request.URL.Query()) > 0 {
		payload["query"] = c.Request.URL.Query()
	}

	if len(c.Params) > 0 {
		pathParams := map[string]string{}
		for _, p := range c.Params {
			pathParams[p.Key] = p.Value
		}
		payload["path_params"] = pathParams
	}

	if len(body) > 0 {
		var obj interface{}
		if err := json.Unmarshal(body, &obj); err == nil {
			payload["body"] = sanitizeJSON(obj)
		}
	}

	if len(payload) == 0 {
		return ""
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(b)
}

func sanitizeJSON(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		out := map[string]interface{}{}
		for k, vv := range t {
			if isSensitiveKey(k) {
				out[k] = "***"
				continue
			}
			out[k] = sanitizeJSON(vv)
		}
		return out
	case []interface{}:
		out := make([]interface{}, 0, len(t))
		for _, vv := range t {
			out = append(out, sanitizeJSON(vv))
		}
		return out
	default:
		return v
	}
}

func isSensitiveKey(k string) bool {
	k = strings.ToLower(strings.TrimSpace(k))
	if k == "" {
		return false
	}
	sensitiveKeys := []string{
		"password",
		"token",
		"refresh_token",
		"refreshtoken",
		"id_card_no",
		"personal_id_card_no",
		"principal_id_card_no",
		"private_key",
		"alipay_public_key",
		"api_key",
		"secret",
	}
	for _, s := range sensitiveKeys {
		if k == s {
			return true
		}
	}
	return false
}

