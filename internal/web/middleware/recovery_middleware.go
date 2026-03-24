/**
 * Description：
 * FileName：recovery_middleware.go
 * Author：CJiaの用心
 * Create：2026/3/21 23:42:50
 * Remark：
 */

package middleware

import (
	"fmt"
	"github.com/carefuly/careful-gin/config"
	"github.com/carefuly/careful-gin/pkg/ginx/response"
	"github.com/gin-gonic/gin"
	"net/http"
)

type RecoveryMiddlewareBuilder struct {
	config *config.Config
}

func NewRecoveryMiddlewareBuilder(config *config.Config) *RecoveryMiddlewareBuilder {
	return &RecoveryMiddlewareBuilder{
		config: config,
	}
}

func (r *RecoveryMiddlewareBuilder) Build() gin.HandlerFunc {
	// 自定义错误恢复逻辑，捕获 panic 并返回友好响应
	return gin.CustomRecovery(func(ctx *gin.Context, err interface{}) {
		response.NewResponse().Error(
			ctx,
			http.StatusInternalServerError,
			"服务器内部错误",
			gin.H{
				"error": fmt.Sprintf("%v", err),
			},
		)
		ctx.Abort()
	})
}
