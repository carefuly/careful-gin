/**
 * Description：
 * FileName：types.go
 * Author：CJiaの用心
 * Create：2026/3/24 14:07:35
 * Remark：
 */

package types

import (
	"bytes"
	"encoding/json"
	"github.com/carefuly/careful-gin/pkg/ginx/response"
	"github.com/gin-gonic/gin"
)

// GinResponseWriter 自定义 Gin 响应写入器
type GinResponseWriter struct {
	gin.ResponseWriter
	Body *bytes.Buffer
}

func (crw *GinResponseWriter) Write(b []byte) (int, error) {
	// 记录响应数据
	crw.Body.Write(b)
	return crw.ResponseWriter.Write(b)
}

func (crw *GinResponseWriter) Format(src string) response.Response {
	var result response.Response
	err := json.Unmarshal([]byte(src), &result)
	if err != nil {
		return response.Response{}
	}
	return result
}
