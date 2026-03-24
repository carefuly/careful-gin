/**
 * Description：
 * FileName：config_adapter.go
 * Author：CJiaの用心
 * Create：2026/3/19 22:15:29
 * Remark：
 */

package logger

import (
	"fmt"
	"github.com/carefuly/careful-gin/config"
	"go.uber.org/zap"
	"path/filepath"
	"strings"
)

// 全局多通道日志实例
var (
	// DefaultLogger 默认全局日志
	DefaultLogger *Logger

	// AccessLogger 各通道日志实例
	AccessLogger   *Logger
	ErrorLogger    *Logger
	SQLLogger      *Logger
	BusinessLogger *Logger

	// AccessHelper 各通道日志辅助工具
	AccessHelper   *LogHelper
	ErrorHelper    *LogHelper
	SqlHelper      *LogHelper
	BusinessHelper *LogHelper
)

// InitLoggerFromConfig 从新配置初始化多通道日志系统
func InitLoggerFromConfig(config *config.Config) error {
	if config == nil {
		return fmt.Errorf("日志配置不能为空")
	}

	// 1. 初始化默认日志 - 全局
	defaultLogger, err := createLoggerFromSection(
		config.Log.Default.Driver,
		config.Log.Default.Level,
		config.Log.Default.Format,
		config.Log.File.Path,
		config.Log.File.Filename,
		config.Log.File.MaxSize,
		config.Log.File.MaxAge,
		config.Log.File.RotationTime, // 这里RotationTime暂未使用，可忽略
		config.Log.Console.Color,
	)
	if err != nil {
		return fmt.Errorf("初始化默认日志失败 >>> %v", err)
	}
	DefaultLogger = defaultLogger

	// 替换全局zap logger
	zap.ReplaceGlobals(defaultLogger.Logger)

	// 2. 初始化各通道日志
	// 2.1 访问日志
	AccessLogger, err = createLoggerFromSection(
		config.Log.Channels.Access.Driver,
		config.Log.Channels.Access.Level,
		config.Log.Channels.Access.Format,
		config.Log.File.Path,
		config.Log.Channels.Access.Filename,
		config.Log.File.MaxSize,
		config.Log.File.MaxAge,
		config.Log.File.RotationTime,
		config.Log.Console.Color,
	)
	if err != nil {
		return fmt.Errorf("初始化访问日志失败 >>> %v", err)
	}
	AccessHelper = NewLogHelper(AccessLogger.Logger)

	// 2.2 错误日志
	ErrorLogger, err = createLoggerFromSection(
		config.Log.Channels.Error.Driver,
		config.Log.Channels.Error.Level,
		config.Log.Channels.Error.Format,
		config.Log.File.Path,
		config.Log.Channels.Error.Filename,
		config.Log.File.MaxSize,
		config.Log.File.MaxAge,
		config.Log.File.RotationTime,
		config.Log.Console.Color,
	)
	if err != nil {
		return fmt.Errorf("初始化错误日志失败 >>> %v", err)
	}
	ErrorHelper = NewLogHelper(ErrorLogger.Logger)

	// 2.3 SQL日志（可选启用）
	if config.Log.Channels.SQL.Enabled {
		SQLLogger, err = createLoggerFromSection(
			config.Log.Channels.SQL.Driver,
			config.Log.Channels.SQL.Level,
			config.Log.Channels.SQL.Format,
			config.Log.File.Path,
			config.Log.Channels.SQL.Filename,
			config.Log.File.MaxSize,
			config.Log.File.MaxAge,
			config.Log.File.RotationTime,
			config.Log.Console.Color,
		)
		if err != nil {
			return fmt.Errorf("初始化SQL日志失败 >>> %v", err)
		}
		SqlHelper = NewLogHelper(SQLLogger.Logger)
	} else {
		// 禁用时创建空日志（不会输出任何内容）
		SQLLogger = NewLogger(&LogConfig{
			Encoding:    EncodingConsole,
			OutputPath:  OutputStdout,
			Level:       PanicLevel, // 最高级别，基本不输出
			ColorOutput: false,
		})
		SqlHelper = NewLogHelper(SQLLogger.Logger)
	}

	// 2.4 业务日志
	BusinessLogger, err = createLoggerFromSection(
		config.Log.Channels.Business.Driver,
		config.Log.Channels.Business.Level,
		config.Log.Channels.Business.Format,
		config.Log.File.Path,
		config.Log.Channels.Business.Filename,
		config.Log.File.MaxSize,
		config.Log.File.MaxAge,
		config.Log.File.RotationTime,
		config.Log.Console.Color,
	)
	if err != nil {
		return fmt.Errorf("初始化业务日志失败 >>> %v", err)
	}
	BusinessHelper = NewLogHelper(BusinessLogger.Logger)

	// 打印初始化成功日志
	defaultLogger.Info("✅ 多通道日志系统初始化完成",
		zap.String("default_level", config.Log.Default.Level),
		zap.String("log_path", config.Log.File.Path),
		zap.String("access_log", config.Log.Channels.Access.Filename+".log"),
		zap.String("error_log", config.Log.Channels.Error.Filename+".log"),
		zap.Bool("sql_log_enabled", config.Log.Channels.SQL.Enabled),
	)

	return nil
}

// createLoggerFromSection 把配置片段转成LogConfig并创建Logger
func createLoggerFromSection(
	driver,
	levelStr,
	format,
	logPath,
	filename string,
	maxSize,
	maxAge,
	rotationTime int, // rotationTime暂未使用
	color bool,
) (*Logger, error) {
	// 1. 解析日志级别
	level, err := parseLogLevel(levelStr)
	if err != nil {
		return nil, err
	}

	// 2. 确定输出路径
	var outputPath string
	switch strings.ToLower(driver) {
	case "console":
		outputPath = OutputStdout
	case "file":
		// 拼接文件路径：logPath/filename.log
		outputPath = filepath.Join(logPath, filename+".log")
	default:
		// 默认输出到控制台
		outputPath = OutputStdout
	}

	// 3. 确定编码格式
	var encoding string
	if strings.ToLower(format) == "json" {
		encoding = EncodingJSON
	} else {
		encoding = EncodingConsole
	}

	// 4. 构建LogConfig（复用你的原有结构）
	logCfg := &LogConfig{
		Encoding:     encoding,
		OutputPath:   outputPath,
		Level:        level,
		ColorOutput:  color, // 仅console格式生效
		EnableCaller: true,  // 开启调用位置记录
		Rotation: &RotationConfig{
			MaxSizeMB:  maxSize, // 单个文件最大MB
			MaxBackups: 10,      // 保留10个备份文件（可根据需要调整）
			MaxAgeDays: maxAge,  // 保留天数
			Compress:   true,    // 压缩旧日志
		},
	}

	// 5. 创建Logger实例（复用你的NewLogger）
	return NewLogger(logCfg), nil
}

// parseLogLevel 把配置字符串级别转成LogLevel
func parseLogLevel(levelStr string) (LogLevel, error) {
	switch strings.ToLower(levelStr) {
	case "trace":
		return DebugLevel, nil // zap无trace级别，映射到debug
	case "debug":
		return DebugLevel, nil
	case "info":
		return InfoLevel, nil
	case "warn":
		return WarnLevel, nil
	case "error":
		return ErrorLevel, nil
	case "fatal":
		return FatalLevel, nil
	case "panic":
		return PanicLevel, nil
	default:
		return InfoLevel, fmt.Errorf("无效的日志级别 >>> %s，默认使用info", levelStr)
	}
}

// GetDefaultLogger 获取默认全局日志实例
func GetDefaultLogger() *zap.Logger {
	if DefaultLogger != nil {
		return DefaultLogger.Logger
	}
	// 兜底：创建默认开发环境日志
	return NewDevelopmentLogger().Logger
}
