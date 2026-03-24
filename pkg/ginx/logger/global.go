/**
 * Description：
 * FileName：global.go
 * Author：CJiaの用心
 * Create：2026/3/21 13:37:31
 * Remark：
 */

package logger

import "go.uber.org/zap"

// Global 全局日志工具
var Global *LogHelper

// InitGlobalLogger 初始化全局日志工具
func InitGlobalLogger(logger *zap.Logger) {
	// 确保调用位置准确
	Global = NewLogHelper(logger.WithOptions(zap.AddCallerSkip(0)))
}

// Info 封装常用日志方法
func Info(msg string, fields ...zap.Field) {
	Global.logger.Info(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	Global.logger.Warn(msg, fields...)
}

func Debug(msg string, fields ...zap.Field) {
	Global.logger.Debug(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	Global.logger.Error(msg, fields...)
}
