/**
 * Description：
 * FileName：home.go
 * Author：CJiaの用心
 * Create：2026/3/19 01:23:42
 * Remark：
 */

package index

import (
	"github.com/carefuly/careful-gin/config"
	"github.com/carefuly/careful-gin/pkg/ginx/response"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

// TestRequest 测试请求
type TestRequest struct {
	Username string `json:"username" default:""` // 用户名
	Password string `json:"password" default:""` // 密码
	Age      int    `json:"age" default:"18"`    // 年龄
	Sort     int    `json:"sort" default:"1"`    // 排序
	Remark   string `json:"remark" default:""`   // 备注
}

type HomeHandler interface {
	RegisterRoutes(router *gin.RouterGroup)
	Test(ctx *gin.Context)
	HelloWord(ctx *gin.Context)
}

type homeHandler struct {
	config *config.Config
}

func NewHomeHandler(config *config.Config) HomeHandler {
	return &homeHandler{
		config: config,
	}
}

// RegisterRoutes 注册路由
func (h *homeHandler) RegisterRoutes(router *gin.RouterGroup) {
	base := router.Group("/home")
	base.POST("/test", h.Test)
	base.GET("/hello", h.HelloWord)
}

// Test
// @Summary 测试
// @Description 测试
// @Tags Index/Home
// @Accept application/json
// @Produce application/json
// @Param status query bool false "状态" default(true)
// @Param level query int true "等级" default(1)
// @Param name query string false "姓名"
// @Param email query string false "邮箱"
// @Param mobile query string false "手机号"
// @Param TestRequest body TestRequest true "请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v1/home/test [post]
func (h *homeHandler) Test(ctx *gin.Context) {
	var req TestRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		// validate.NewValidatorErrorHandler(h.rely.Trans).Handle(ctx, err)
		return
	}

	statusStr := ctx.DefaultQuery("status", "true")
	status, err := strconv.ParseBool(statusStr)
	if err != nil { // 空字符串、非法值都会触发错误，此时用默认值
		status = true
	}

	level, _ := strconv.Atoi(ctx.DefaultQuery("level", "1"))
	name := ctx.DefaultQuery("name", "")
	email := ctx.DefaultQuery("email", "")
	mobile := ctx.DefaultQuery("mobile", "")

	response.NewResponse().Success(ctx, "测试成功", gin.H{
		"body": req,
		"query": gin.H{
			"status": status,
			"level":  level,
			"name":   name,
			"email":  email,
			"mobile": mobile,
		},
	})
}

// HelloWord
// @Summary HelloWord
// @Description HelloWord
// @Tags Index/Home
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /v1/home/hello [get]
func (h *homeHandler) HelloWord(ctx *gin.Context) {
	// start := time.Now()

	// 接收参数
	// name := c.Query("name")

	data := make(map[string]interface{})
	now := time.Now()

	data["data"] = "Hello CarefulGin!"
	data["name"] = "who care!"
	data["time"] = now

	response.NewResponse().Success(ctx, "SUCCESS", data)

	// 业务监控示例
	// 记录API调用次数
	// if counter := middleware.BusinessCounter("api_calls", []string{"endpoint", "status"}); counter != nil {
	// 	counter.WithLabelValues("/index/hello", "success").Inc()
	// }

	// 记录API响应时间
	// if histogram := middleware.BusinessHistogram("api_duration", []string{"endpoint"}, nil); histogram != nil {
	// 	histogram.WithLabelValues("/index/hello").Observe(time.Since(start).Seconds())
	// }

	// 记录业务日志
	// middleware.BusinessLogger("info", "Hello API called", map[string]interface{}{
	// 	"endpoint":      "/index/hello",
	// 	"timestamp":     now,
	// 	"response_data": data,
	// })

	// c.JSON(http.StatusOK, gin.H{
	// 	"code": 200,
	// 	"msg":  "SUCCESS",
	// 	"data": data,
	// })
}
