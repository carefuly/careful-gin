/**
 * Description：
 * FileName：index.go
 * Author：CJiaの用心
 * Create：2026/3/19 01:03:05
 * Remark：
 */

package index

import (
	"github.com/carefuly/careful-gin/config"
	"github.com/gin-gonic/gin"
)

type Router struct {
	config *config.Config
	router *gin.RouterGroup
}

func NewRouter(config *config.Config, router *gin.RouterGroup) *Router {
	return &Router{
		config: config,
		router: router,
	}
}

func (r *Router) RegisterRoutes() {
	// 首页
	NewHomeRouter(r.config, r.router).RegisterRouter()
}
