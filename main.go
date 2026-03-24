/**
 * Description：
 * FileName：main.go
 * Author：CJiaの用心
 * Create：2026/3/18 22:17:12
 * Remark：
 */

package main

import (
	"fmt"
	"github.com/carefuly/careful-gin/ioc"
	"go.uber.org/zap"
)

// @title CarefulGin 高性能Go Web框架(基于ThinkGin)
// @version 1.0.0
// @description CarefulGin 为Go开发设计的高性能Web框架，让开发更简单，让性能更卓越。
// @description 功能模块包括: Go框架,高性能框架,Web框架,Gin框架,Go开发,后端开发,微服务,API开发,Golang,Go语言框架,RESTFul API,高并发,轻量级框架。

// @termsOfService http://swagger.io/terms
// @contact.name CJiaの用心 - 技术支持
// @contact.url http://www.swagger.io/support
// @contact.email 2224693191@qq.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api
// @schemes http

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 JWT认证令牌，格式: "Bearer {token}"

// @externalDocs.description    开源代码库
// @externalDocs.url            https://github.com/carefuly/careful-gin
func main() {
	// 初始化配置管理器
	configManager := ioc.InitConfig()
	// 启动配置文件监听
	if err := configManager.StartWatching(); err != nil {
		fmt.Println("启动配置文件监听失败", err)
		return
	}
	defer configManager.StopWatching()

	// LogRus初始化日志
	// logRusLoggerManager := ioc.InitLogRusLogger(configManager.Config)
	// configManager.Config.LoGrusLogger = logRusLoggerManager.GetLogger()

	// Zap初始化日志
	// 正常初始化
	zapLoggerManager := ioc.InitZapLogger(configManager.Config)
	configManager.Config.ZapLogger = zapLoggerManager.GetLogger()

	// 初始化数据库池
	// dbPool := ioc.InitDbPool(configManager.Config)
	// configManager.Config.Db = config.Database{
	// 	Careful: dbPool.Careful,
	// }

	// 初始化缓存
	// configManager.Config.Redis = ioc.InitCache(configManager.Config)

	// 初始化服务器
	server := ioc.NewServer("zh", configManager.Config)

	// 初始化翻译器
	if err := server.InitTranslator(); err != nil {
		zap.S().Fatal("翻译器初始化失败", zap.Error(err))
	}

	// 初始化Web服务器
	server.InitWebServer()

	// 启动服务
	if err := server.Run(configManager.Config.Server.HTTP.Host, configManager.Config.Server.HTTP.Port); err != nil {
		zap.S().Error("服务运行失败", zap.Error(err))
	}
}

func Log() {
	// loggerManager :=
	// 多通道初始化
	// loggerManager := ioc.InitMultiChannelLogger(configManager.Config)
	// configManager.Config.ZapLogger = loggerManager.GetLogger()

	// // LogRus初始化日志
	// // loggerManager := ioc.InitLogRusLogger(configManager.Config)
	// // configManager.Config.LoGrusLogger = loggerManager.GetLogger()

	// 3. 使用示例
	// 3.1 默认全局日志
	// zap.L().Info("系统启动成功",
	// 	zap.String("app", "demo"),
	// 	zap.String("env", "prod"),
	// 	zap.String("version", "1.0.0"),
	// )

	// // 3.2 访问日志（带彩色API日志）
	// logger.AccessHelper.API("GET", "/api/v1/user", 200, 12*time.Millisecond,
	// 	zap.Int("user_id", 1001),
	// 	zap.String("ip", "127.0.0.1"),
	// )
	//
	// // 3.3 错误日志（带彩色错误提示）
	// logger.ErrorHelper.Error("数据库查询失败",
	// 	os.ErrNotExist,
	// 	zap.String("sql", "SELECT * FROM users WHERE id = ?"),
	// 	zap.Int("user_id", 1001),
	// )
	//
	// // 3.4 业务日志（带彩色成功提示）
	// logger.BusinessHelper.Success("订单创建成功",
	// 	zap.String("order_id", "ORD123456"),
	// 	zap.Float64("amount", 99.9),
	// 	zap.Int("user_id", 1001),
	// )
	//
	// // 3.5 SQL日志（带彩色数据库日志）
	// logger.SqlHelper.Database("SELECT", "users", 1, 5*time.Millisecond,
	// 	zap.String("sql", "SELECT * FROM users WHERE id = 1001"),
	// )
	//
	// // 3.6 性能监控日志（带彩色耗时提示）
	// logger.BusinessHelper.Performance("数据导出", 250*time.Millisecond)
	//
	// // 3.7 进度日志
	// logger.AccessHelper.Progress("文件上传", 50, 100)
}
