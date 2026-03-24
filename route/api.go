/**
 * Description：
 * FileName：api.go
 * Author：CJiaの用心
 * Create：2026/3/19 00:58:11
 * Remark：
 */

package route

import (
	"github.com/carefuly/careful-gin/config"
	"github.com/carefuly/careful-gin/docs"
	"github.com/carefuly/careful-gin/internal/web/router"
	"github.com/carefuly/careful-gin/pkg/ginx/response"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"net/http"
)

// RegisterAPIRoutes 注册API路由
func RegisterAPIRoutes(engine *gin.Engine, config *config.Config) {
	// API根路径
	apiPrefix := "/api"
	docs.SwaggerInfo.BasePath = apiPrefix

	// 注册Swagger文档
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	// 创建API路由组
	apiGroup := engine.Group(apiPrefix)
	{
		// 版本化路由组
		v1 := apiGroup.Group("/v1")
		{
			// 注册各个模块的API路由
			router.InitRouter(config, v1)
		}
	}

	// 注册404处理
	engine.NoRoute(func(ctx *gin.Context) {
		response.NewResponse().Error(ctx, http.StatusNotFound, "未找到资源，请重试", nil)
	})
}
