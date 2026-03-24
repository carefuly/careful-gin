/**
 * Description：
 * FileName：logger_middleware.go
 * Author：CJiaの用心
 * Create：2026/3/21 23:17:03
 * Remark：
 */

package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/carefuly/careful-gin/config"
	"github.com/carefuly/careful-gin/internal/web/types"
	"github.com/carefuly/careful-gin/pkg/ginx/logger"
	_string "github.com/carefuly/careful-gin/pkg/utils/common/string"
	"github.com/carefuly/careful-gin/pkg/utils/request_utils"
	"github.com/gin-gonic/gin"
	"github.com/mssola/user_agent"
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"io"
	"strings"
	"time"
)

// LogRus

type LogRusLoggerMiddlewareBuilder struct {
	config  *config.Config
	handler []gin.HandlerFunc
}

func NewLogRusLoggerMiddlewareBuilder(config *config.Config) *LogRusLoggerMiddlewareBuilder {
	return &LogRusLoggerMiddlewareBuilder{
		config: config,
	}
}

func (l *LogRusLoggerMiddlewareBuilder) LoggerToFile() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 开始时间
		startTime := time.Now()
		// 处理请求
		ctx.Next()
		// 结束时间
		endTime := time.Now()
		// 执行时间
		latencyTime := endTime.Sub(startTime)
		// 请求方式
		reqMethod := ctx.Request.Method
		// 请求路由
		reqUri := ctx.Request.RequestURI
		// 状态码
		statusCode := ctx.Writer.Status()
		// 请求IP
		clientIP := request_utils.GetNormalizedRequestIP(ctx)
		// 用户代理
		userAgent := ctx.Request.UserAgent()
		// 日志格式
		l.config.LoGrusLogger.WithFields(logrus.Fields{
			"status_code":  statusCode,
			"latency_time": latencyTime,
			"client_ip":    clientIP,
			"req_method":   reqMethod,
			"req_uri":      reqUri,
			"user_agent":   userAgent,
		}).Info("HTTP Request")
	}
}

func (l *LogRusLoggerMiddlewareBuilder) Build() []gin.HandlerFunc {
	var handlers []gin.HandlerFunc
	handlers = append(handlers, l.LoggerToFile())
	return handlers
}

// Zap

type ZapLoggerMiddlewareBuilder struct {
	config  *config.Config
	handler []gin.HandlerFunc
}

func NewZapLoggerMiddlewareBuilder(config *config.Config) *ZapLoggerMiddlewareBuilder {
	return &ZapLoggerMiddlewareBuilder{
		config:  config,
		handler: make([]gin.HandlerFunc, 0),
	}
}

// LoggerToConsole 日志记录到控制台
func (z *ZapLoggerMiddlewareBuilder) LoggerToConsole() *ZapLoggerMiddlewareBuilder {
	z.handler = append(z.handler, func(ctx *gin.Context) {
		// 过滤不需要记录日志的路由
		if _string.ContainsAnySubstring(
			ctx.Request.URL.Path,
			"swagger",
		) {
			ctx.Next()
		} else {
			// 开始时间
			startTime := time.Now()
			// 获取Content-Type
			contentType := ctx.Request.Header.Get("Content-Type")
			// 读取请求体
			var requestBody any
			var uploadFiles []string // 存储上传的文件名
			// 只在有请求体时读取
			if ctx.Request.Body != nil && ctx.Request.ContentLength > 0 {
				bodyBytes, err := io.ReadAll(ctx.Request.Body)
				if err == nil {
					// 恢复请求体
					ctx.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
					// 核心优化：清理请求体中的换行、多余空格
					rawBody := string(bodyBytes)
					// 移除所有换行符、制表符
					cleanBody := strings.ReplaceAll(rawBody, "\\", "")
					cleanBody = strings.ReplaceAll(rawBody, "\n", "")
					cleanBody = strings.ReplaceAll(cleanBody, "\t", "")
					// 可选：移除多余的空格（保留单个空格）
					cleanBody = strings.Join(strings.Fields(cleanBody), " ")

					// 如果是JSON类型，尝试格式化为紧凑的JSON
					if strings.Contains(strings.ToLower(contentType), "application/json") {
						var jsonData interface{}
						// 尝试解析JSON，解析成功则输出紧凑JSON，失败则输出清理后的字符串
						if err := json.Unmarshal([]byte(cleanBody), &jsonData); err == nil {
							requestBody = jsonData // 原生JSON对象
						} else {
							requestBody = cleanBody // 解析失败则存字符串
						}
					} else {
						// 非JSON类型直接使用清理后的字符串
						requestBody = cleanBody
					}

					// 解析文件上传
					if strings.Contains(strings.ToLower(contentType), "multipart/form-data") {
						if err := ctx.Request.ParseMultipartForm(int64(z.config.Server.HTTP.MaxHeaderBytes)); err == nil {
							for _, fileHeaders := range ctx.Request.MultipartForm.File {
								for _, header := range fileHeaders {
									uploadFiles = append(uploadFiles, header.Filename)
								}
							}
						}
					}
				}
			}
			// 处理请求
			ctx.Next()
			// 结束时间
			endTime := time.Now()
			// 结束时间
			latencyTime := endTime.Sub(startTime)
			// 获取请求信息
			requestIP := request_utils.GetNormalizedRequestIP(ctx)
			requestPath := ctx.Request.URL.Path
			requestURL := ctx.Request.RequestURI
			requestMethod := ctx.Request.Method
			requestStatus := ctx.Writer.Status()
			requestQuery := ctx.Request.URL.RawQuery
			userAgent := ctx.Request.UserAgent()
			// 记录日志
			z.config.ZapLogger.Warn("控制台日志记录成功",
				zap.String("request_time", fmt.Sprintf("%v", latencyTime)),
				zap.String("content_type", contentType),
				zap.String("ip", requestIP),
				zap.String("path", requestPath),
				zap.String("url", requestURL),
				zap.String("method", requestMethod),
				zap.Int("status", requestStatus),
				zap.Any("query", requestQuery),
				zap.Any("body", requestBody),
				zap.Strings("upload_files", uploadFiles),
				zap.String("user_agent", userAgent),
			)
		}
	})
	return z
}

// LoggerToFile 日志记录到文件
func (z *ZapLoggerMiddlewareBuilder) LoggerToFile() *ZapLoggerMiddlewareBuilder {
	z.handler = append(z.handler, func(ctx *gin.Context) {
		// 过滤不需要记录日志的路由
		if _string.ContainsAnySubstring(
			ctx.Request.URL.Path,
			"swagger",
		) {
			ctx.Next()
		} else {
			// 开始时间
			startTime := time.Now()
			// 获取Content-Type
			contentType := ctx.Request.Header.Get("Content-Type")
			// 读取请求体
			var requestBody any
			var uploadFiles []string // 存储上传的文件名
			// 只在有请求体时读取
			if ctx.Request.Body != nil && ctx.Request.ContentLength > 0 {
				bodyBytes, err := io.ReadAll(ctx.Request.Body)
				if err == nil {
					// 恢复请求体
					ctx.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
					// 核心优化：清理请求体中的换行、多余空格
					rawBody := string(bodyBytes)
					// 移除所有换行符、制表符
					cleanBody := strings.ReplaceAll(rawBody, "\\", "")
					cleanBody = strings.ReplaceAll(rawBody, "\n", "")
					cleanBody = strings.ReplaceAll(cleanBody, "\t", "")
					// 可选：移除多余的空格（保留单个空格）
					cleanBody = strings.Join(strings.Fields(cleanBody), " ")

					// 如果是JSON类型，尝试格式化为紧凑的JSON
					if strings.Contains(strings.ToLower(contentType), "application/json") {
						var jsonData interface{}
						// 尝试解析JSON，解析成功则输出紧凑JSON，失败则输出清理后的字符串
						if err := json.Unmarshal([]byte(cleanBody), &jsonData); err == nil {
							requestBody = jsonData // 原生JSON对象
						} else {
							requestBody = cleanBody // 解析失败则存字符串
						}
					} else {
						// 非JSON类型直接使用清理后的字符串
						requestBody = cleanBody
					}

					// 解析文件上传
					if strings.Contains(strings.ToLower(contentType), "multipart/form-data") {
						if err := ctx.Request.ParseMultipartForm(int64(z.config.Server.HTTP.MaxHeaderBytes)); err == nil {
							for _, fileHeaders := range ctx.Request.MultipartForm.File {
								for _, header := range fileHeaders {
									uploadFiles = append(uploadFiles, header.Filename)
								}
							}
						}
					}
				}
			}
			// 创建响应写入器
			crw := &types.GinResponseWriter{
				ResponseWriter: ctx.Writer,
				Body:           bytes.NewBuffer(nil),
			}
			ctx.Writer = crw
			// 处理请求
			ctx.Next()
			// 结束时间
			endTime := time.Now()
			// 结束时间
			latencyTime := endTime.Sub(startTime)
			// 获取请求信息
			requestIP := request_utils.GetNormalizedRequestIP(ctx)
			requestPath := ctx.Request.URL.Path
			requestURL := ctx.Request.RequestURI
			requestMethod := ctx.Request.Method
			requestStatus := ctx.Writer.Status()
			requestQuery := ctx.Request.URL.RawQuery
			userAgent := ctx.Request.UserAgent()
			ua := user_agent.New(userAgent)
			browserName, _ := ua.Browser()
			osName := ua.OS()
			// 获取响应数据
			responseBody := crw.Body.String()
			responseJson := crw.Format(responseBody)

			// TODO: 待完善当前API请求的用户名
			// TODO: 自定义的内部错误
			// TODO: 记录到数据库

			// GET请求不记录本地
			if requestMethod != "GET" {
				logs := z.StorageFileLog(ctx, requestPath)
				logs.Warn("日志持久化成功",
					zap.String("request_username", ""),
					zap.String("request_time", fmt.Sprintf("%v", latencyTime)),
					zap.String("content_type", contentType),
					zap.String("request_ip", requestIP),
					zap.String("request_path", requestPath),
					zap.String("request_url", requestURL),
					zap.String("request_method", requestMethod),
					zap.Int("request_status", requestStatus),
					zap.Any("request_query", requestQuery),
					zap.Any("request_body", requestBody),
					zap.Strings("upload_files", uploadFiles),
					zap.String("request_browser", browserName),
					zap.String("request_os", osName),
					zap.String("user_agent", userAgent),
					zap.Int("request_code", responseJson.Code),
					zap.Any("request_result", responseJson),
					zap.String("request_internal", ""),
				)
			}
		}
	})
	return z
}

// StorageFileLog 持久化文件日志
func (z *ZapLoggerMiddlewareBuilder) StorageFileLog(c *gin.Context, path string) *logger.Logger {
	logCfg := &logger.LogConfig{
		Encoding:     logger.EncodingJSON,             // 使用JSON格式
		OutputPath:   logger.DefaultDynamicPath(path), // 自定义文件路径
		Level:        logger.WarnLevel,                // 设置为调试级别，便于开发调试
		ColorOutput:  z.config.Log.Console.Color,      // 启用彩色输出，提升日志可读性
		EnableCaller: true,                            // 记录调用位置，便于问题定位
	}

	// 配置文件轮转
	logCfg.Rotation = &logger.RotationConfig{
		MaxSizeMB:  z.config.Log.File.MaxSize,
		MaxBackups: 1,
		MaxAgeDays: z.config.Log.File.MaxAge,
		Compress:   z.config.Log.File.Compress,
	}

	return logger.NewLogger(logCfg)
}

// GetResValue 获取请求头值
func (z *ZapLoggerMiddlewareBuilder) GetResValue(c *gin.Context, key string) string {
	value, exists := c.Get(key)
	if !exists {
		return ""
	}
	return value.(string)
}

func (z *ZapLoggerMiddlewareBuilder) Build() []gin.HandlerFunc {
	return z.handler
}
