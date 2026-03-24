/**
 * Description：
 * FileName：cors_middleware.go
 * Author：CJiaの用心
 * Create：2026/3/21 19:24:27
 * Remark：
 */

package middleware

import (
	"github.com/carefuly/careful-gin/config"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"strings"
	"time"
)

// CorsMiddlewareBuilder 跨域中间件
type CorsMiddlewareBuilder struct {
	config *config.Config
}

func NewCorsMiddlewareBuilder(config *config.Config) *CorsMiddlewareBuilder {
	return &CorsMiddlewareBuilder{
		config: config,
	}
}

func (c *CorsMiddlewareBuilder) Build() gin.HandlerFunc {
	// 从配置中读取 CORS 配置，没有则用默认值
	corsCfg := config.CorsConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"POST", "DELETE", "PUT", "GET", "OPTIONS", "UPDATE"},
		AllowHeaders: []string{"Origin", "Accept", "Content-Type", "Authorization"},
		// 响应头
		ExposeHeaders: []string{"Content-Length", "Access-Control-Allow-Origin", "Access-Control-Allow-Headers"},
		// 是否允许带 cookie 之类的东西
		AllowCredentials: true,
		MaxAge:           86400,
	}

	// 解析配置文件中的自定义配置
	if cfg, ok := c.config.Middleware.Config["cors"].(map[string]interface{}); ok {
		if origins, ok := cfg["allow_origins"].([]interface{}); ok {
			corsCfg.AllowOrigins = make([]string, len(origins))
			for i, o := range origins {
				corsCfg.AllowOrigins[i] = o.(string)
			}
		}
		if methods, ok := cfg["allow_methods"].([]interface{}); ok {
			corsCfg.AllowMethods = make([]string, len(methods))
			for i, m := range methods {
				corsCfg.AllowMethods[i] = m.(string)
			}
		}
		if headers, ok := cfg["allow_headers"].([]interface{}); ok {
			corsCfg.AllowHeaders = make([]string, len(headers))
			for i, h := range headers {
				corsCfg.AllowHeaders[i] = h.(string)
			}
		}
		if exposeHeaders, ok := cfg["expose_headers"].([]interface{}); ok {
			corsCfg.ExposeHeaders = make([]string, len(exposeHeaders))
			for i, h := range exposeHeaders {
				corsCfg.ExposeHeaders[i] = h.(string)
			}
		}
		if allowCred, ok := cfg["allow_credentials"].(bool); ok {
			corsCfg.AllowCredentials = allowCred
		}
		if maxAge, ok := cfg["max_age"].(int); ok {
			corsCfg.MaxAge = maxAge
		}
	}

	return cors.New(cors.Config{
		AllowOrigins: corsCfg.AllowOrigins,
		AllowMethods: corsCfg.AllowMethods,
		AllowHeaders: corsCfg.AllowHeaders,
		// 响应头
		ExposeHeaders: corsCfg.ExposeHeaders,
		// 是否允许带 cookie 之类的东西
		AllowCredentials: true,
		// 自定义 Origin 验证逻辑
		AllowOriginFunc: func(origin string) bool {
			if strings.HasPrefix(origin, "http://localhost") {
				// 开发环境
				return true
			}
			// 如果配置了具体域名，这里可以扩展
			// strings.Contains(origin, "your_url.com")
			for _, allowed := range corsCfg.AllowOrigins {
				if allowed == "*" || allowed == origin {
					return true
				}
			}
			return false
		},
		MaxAge: time.Duration(corsCfg.MaxAge) * time.Second,
	})
}
