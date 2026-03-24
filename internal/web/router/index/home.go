/**
 * Description：
 * FileName：home.go
 * Author：CJiaの用心
 * Create：2026/3/19 01:19:43
 * Remark：
 */

package index

import (
	"github.com/carefuly/careful-gin/config"
	handlerIndex "github.com/carefuly/careful-gin/internal/web/handler/index"
	"github.com/gin-gonic/gin"
)

type HomeRouter struct {
	config *config.Config
	router *gin.RouterGroup
}

func NewHomeRouter(config *config.Config, router *gin.RouterGroup) *HomeRouter {
	return &HomeRouter{
		config: config,
		router: router,
	}
}

func (r *HomeRouter) RegisterRouter() {
	baseRouter := r.router.Group("/")

	// handler
	homeHandler := handlerIndex.NewHomeHandler(r.config)

	// home
	homeHandler.RegisterRoutes(baseRouter)
}
