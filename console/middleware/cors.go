package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"vhtunnel/console/config"
)

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		conf := config.GlobalConfig.CORS
		if !conf.Enable {
			c.Next()
			return
		}

		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			// 检查 Origin 是否允许
			allowed := false
			for _, o := range conf.AllowOrigins {
				if o == "*" || o == origin {
					allowed = true
					break
				}
			}

			if allowed {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Access-Control-Allow-Methods", strings.Join(conf.AllowMethods, ","))
				c.Header("Access-Control-Allow-Headers", strings.Join(conf.AllowHeaders, ","))
				c.Header("Access-Control-Expose-Headers", strings.Join(conf.ExposeHeaders, ","))
				
				if conf.AllowCredentials {
					c.Header("Access-Control-Allow-Credentials", "true")
				}

				if conf.MaxAge > 0 {
					c.Header("Access-Control-Max-Age", fmt.Sprintf("%d", conf.MaxAge))
				}
			}
		}

		// 处理预检请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
