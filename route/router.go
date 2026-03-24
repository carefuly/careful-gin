/**
 * Description：
 * FileName：route.go
 * Author：CJiaの用心
 * Create：2026/3/19 00:38:20
 * Remark：
 */

package route

import (
	"github.com/carefuly/careful-gin/config"
	"github.com/carefuly/careful-gin/internal/web/middleware"
	"github.com/carefuly/careful-gin/pkg/ginx/response"
	"github.com/gin-gonic/gin"
	"net/http"
)

// InitRouter 初始化路由器 - 主入口点
func InitRouter(config *config.Config) *gin.Engine {
	// 初始化
	engine := gin.New()

	// 设置运行模式
	gin.SetMode(config.Server.Mode)

	// 注册全局中间件
	registerGlobalMiddleware(engine, config)

	// 注册静态资源和模板
	registerStaticAndTemplates(engine)

	// 注册Web路由 (页面路由)
	registerWebRoutes(engine, config)

	// 注册API路由 (版本化API)
	registerAPIRoutes(engine, config)

	// 注册监控路由
	registerMonitoringRoutes(engine, config)

	return engine
}

// registerGlobalMiddleware 注册全局中间件
func registerGlobalMiddleware(engine *gin.Engine, config *config.Config) {
	// 基础中间件
	engine.Use(gin.Logger())
	engine.Use(gin.Recovery())

	// 跨域中间件
	engine.Use(middleware.NewCorsMiddlewareBuilder(config).Build())

	// 自定义Zap日志中间件
	engine.Use(middleware.NewZapLoggerMiddlewareBuilder(config).
		LoggerToConsole(). // 日志记录到控制台
		LoggerToFile().    // 日志记录到文件
		Build()...,
	)

	// 错误恢复中间件
	engine.Use(middleware.NewRecoveryMiddlewareBuilder(config).Build())

	// TODO：Prometheus监控中间件
	// TODO：限流中间件
	// TODO：JWT认证中间件
}

// registerStaticAndTemplates 注册静态资源和模板
func registerStaticAndTemplates(engine *gin.Engine) {
	// 添加 favicon.ico 的路由处理
	engine.StaticFile("/favicon.svg", "./favicon.svg")

	// 静态文件服务
	engine.Static("/static", "./static")
	engine.Static("/public", "./public")
	engine.Static("/uploads", "./public/uploads")

	// 模板加载 - 支持多模块模板
	engine.LoadHTMLGlob("internal/web/page/*/view/*")
}

// registerWebRoutes 注册Web页面路由
func registerWebRoutes(engine *gin.Engine, config *config.Config) {
	RegisterWebRoutes(engine, config)
}

// registerAPIRoutes 注册API路由
func registerAPIRoutes(engine *gin.Engine, config *config.Config) {
	RegisterAPIRoutes(engine, config)
}

// registerMonitoringRoutes 注册监控相关路由
func registerMonitoringRoutes(engine *gin.Engine, config *config.Config) {
	// 健康检查端点
	engine.GET("/ping", func(ctx *gin.Context) {
		response.NewResponse().Error(ctx, http.StatusOK, "Pong", gin.H{
			"version": config.Application.Version,
		})
	})

	// 详细健康检查
	engine.GET("/health", func(ctx *gin.Context) {
		response.NewResponse().Error(ctx, http.StatusOK, "SUCCESS", gin.H{
			"service": config.Application.Name + " Services",
			"version": config.Application.Version,
		})
	})
}
