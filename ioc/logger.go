/**
 * Description：
 * FileName：logger.go
 * Author：CJiaの用心
 * Create：2026/3/19 22:29:39
 * Remark：
 */

package ioc

import (
	"fmt"
	"github.com/carefuly/careful-gin/config"
	"github.com/carefuly/careful-gin/pkg/ginx/logger"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/rifflock/lfshook"
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"os"
	"path/filepath"
	"time"
)

// LogRusLoggerManager logRus日志管理器
type LogRusLoggerManager struct {
	logger *logrus.Logger
}

// InitLogRusLogger 采用LogRus初始化日志系统
func InitLogRusLogger(config *config.Config) *LogRusLoggerManager {
	log := logrus.New()

	// 设置日志级别
	level, err := logrus.ParseLevel(config.Log.Default.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	// 设置日志格式
	if config.Log.Default.Format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	} else {
		log.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}

	// 创建日志目录
	logPath := config.Log.File.Path
	if err := os.MkdirAll(logPath, 0755); err != nil {
		fmt.Printf("创建日志目录失败 >>> %v\n", err)
		return nil
	}

	// 配置文件轮转
	logFileName := filepath.Join(logPath, config.Log.File.Filename)
	writer, err := rotatelogs.New(
		logFileName+".%Y%m%d.log",
		rotatelogs.WithLinkName(logFileName+".log"),
		rotatelogs.WithMaxAge(time.Duration(config.Log.File.MaxAge)*24*time.Hour),
		rotatelogs.WithRotationTime(time.Duration(config.Log.File.RotationTime)*time.Hour),
	)

	if err != nil {
		fmt.Printf("创建日志轮转器失败 >>> %v\n", err)
		return nil
	}

	// 添加文件 Hook
	log.AddHook(lfshook.NewHook(
		lfshook.WriterMap{
			logrus.DebugLevel: writer,
			logrus.InfoLevel:  writer,
			logrus.WarnLevel:  writer,
			logrus.ErrorLevel: writer,
			logrus.FatalLevel: writer,
			logrus.PanicLevel: writer,
		},
		log.Formatter,
	))

	return &LogRusLoggerManager{
		logger: log,
	}
}

// GetLogger 获取日志器实例
func (lm *LogRusLoggerManager) GetLogger() *logrus.Logger {
	return lm.logger
}

// ZapLoggerManager zap日志管理器
type ZapLoggerManager struct {
	logger *zap.Logger
}

// InitZapLogger 采用Zap初始化日志系统
func InitZapLogger(config *config.Config) *ZapLoggerManager {
	// 创建控制台日志配置 - 启用彩色输出和调用位置记录
	logCfg := &logger.LogConfig{
		Encoding:     logger.EncodingConsole,   // 使用控制台格式以获得更好的可读性
		OutputPath:   logger.OutputStdout,      // 输出到标准输出
		Level:        logger.DebugLevel,        // 设置为调试级别，便于开发调试
		ColorOutput:  config.Log.Console.Color, // 启用彩色输出，提升日志可读性
		EnableCaller: true,                     // 记录调用位置，便于问题定位
	}

	// 配置文件轮转
	logCfg.Rotation = &logger.RotationConfig{
		MaxSizeMB:  config.Log.File.MaxSize,
		MaxBackups: 1,
		MaxAgeDays: config.Log.File.MaxAge,
		Compress:   config.Log.File.Compress,
	}

	// 创建新的日志器实例
	customLogger := logger.NewLogger(logCfg)

	// 关键修复：调整 CallerSkip 层数
	// 原因：zap.ReplaceGlobals 会增加一层调用栈，需要额外跳过
	// zapLogger := customLogger.Logger
	zapLogger := customLogger.WithOptions(zap.AddCallerSkip(0))

	// 替换全局日志器，使其他模块可以直接使用 zap.L()
	zap.ReplaceGlobals(zapLogger)
	logger.InitGlobalLogger(zapLogger)

	return &ZapLoggerManager{
		logger: zapLogger,
	}
}

// InitMultiChannelLogger 从配置初始化多通道日志系统
func InitMultiChannelLogger(config *config.Config) *ZapLoggerManager {
	// 调用适配层初始化多通道日志
	err := logger.InitLoggerFromConfig(config)
	if err != nil {
		panic(fmt.Sprintf("初始化多通道日志失败 >>> %v", err))
	}

	// 返回默认日志的管理器
	return &ZapLoggerManager{
		logger: logger.GetDefaultLogger(),
	}
}

// InitFileLogger 初始化文件日志记录器 - 兼容原有逻辑
func InitFileLogger(filePath string) *ZapLoggerManager {
	// 创建文件日志配置
	logCfg := &logger.LogConfig{
		Encoding:     logger.EncodingJSON, // JSON 格式便于日志分析
		OutputPath:   filePath,            // 指定文件路径
		Level:        logger.InfoLevel,    // 生产环境使用 Info 级别
		ColorOutput:  false,               // 文件输出不需要颜色
		EnableCaller: true,                // 保留调用位置信息
		Rotation: &logger.RotationConfig{ // 配置日志轮转
			MaxSizeMB:  10,   // 单文件最大 10MB
			MaxBackups: 5,    // 保留 5 个备份文件
			MaxAgeDays: 30,   // 保留 30 天
			Compress:   true, // 压缩旧日志文件
		},
	}

	// 创建文件日志器
	customLogger := logger.NewLogger(logCfg)
	zapLogger := customLogger.Logger

	// 记录文件日志初始化信息
	zapLogger.Info("📁 文件日志系统初始化完成",
		zap.String("filePath", filePath),
		zap.String("level", logCfg.Level.String()),
	)

	return &ZapLoggerManager{
		logger: zapLogger,
	}
}

// GetLogger 获取日志器实例
func (lm *ZapLoggerManager) GetLogger() *zap.Logger {
	return lm.logger
}

// Close 关闭日志器，确保所有日志都被写入
func (lm *ZapLoggerManager) Close() error {
	if lm.logger != nil {
		return lm.logger.Sync()
	}
	return nil
}
