/**
 * Description：
 * FileName：web.go
 * Author：CJiaの用心
 * Create：2026/3/19 00:58:15
 * Remark：
 */

package route

import (
	"github.com/carefuly/careful-gin/config"
	routerIndex "github.com/carefuly/careful-gin/internal/web/router/index"
	"github.com/gin-gonic/gin"
	"net/http"
)

// RegisterWebRoutes 注册Web页面路由
func RegisterWebRoutes(engine *gin.Engine, config *config.Config) {
	// 首页路由
	engine.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title":   config.Application.Name,
			"version": config.Application.Version,
		})
	})

	// 传统的Web页面路由组 (兼容现有路由)
	indexGroup := engine.Group("/")
	{
		// 注册首页相关路由
		routerIndex.NewRouter(config, indexGroup).RegisterRoutes()
	}
}
