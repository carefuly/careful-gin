/**
 * Description：
 * FileName：route.go
 * Author：CJiaの用心
 * Create：2026/3/19 01:07:25
 * Remark：
 */

package router

import (
	"github.com/carefuly/careful-gin/config"
	routerIndex "github.com/carefuly/careful-gin/internal/web/router/index"
	"github.com/gin-gonic/gin"
)

// InitRouter 初始化所有路由
func InitRouter(config *config.Config, router *gin.RouterGroup) {
	// 注册首页相关路由
	routerIndex.NewRouter(config, router).RegisterRoutes()
}

