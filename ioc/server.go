/**
 * Description：
 * FileName：server.go
 * Author：CJiaの用心
 * Create：2026/3/19 00:21:36
 * Remark：
 */

package ioc

import (
	"context"
	"errors"
	"fmt"
	"github.com/carefuly/careful-gin/config"
	"github.com/carefuly/careful-gin/route"
	"github.com/fatih/color"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	entranslations "github.com/go-playground/validator/v10/translations/en"
	zhtranslations "github.com/go-playground/validator/v10/translations/zh"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"time"
)

type Server struct {
	locale       string
	staticPath   string
	Translator   ut.Translator
	routerEngine *gin.Engine
	config       *config.Config
}

func NewServer(locale string, config *config.Config) *Server {
	srv := &Server{
		locale: locale,
		config: config,
	}

	return srv
}

func (s *Server) InitTranslator() error {
	// 注册自定义tag名称函数
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("获取验证引擎失败")
	}

	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// 初始化翻译器
	enT := en.New()
	zhT := zh.New()
	uni := ut.New(enT, zhT, enT) // 默认英语，支持中文

	trans, ok := uni.GetTranslator(s.locale)
	if !ok {
		return fmt.Errorf("不支持的语种: %s", s.locale)
	}

	// 注册翻译器
	switch s.locale {
	case "zh":
		if err := zhtranslations.RegisterDefaultTranslations(v, trans); err != nil {
			return err
		}
	default: // 包括en和其他语言都默认使用英语
		if err := entranslations.RegisterDefaultTranslations(v, trans); err != nil {
			return err
		}
	}

	s.Translator = trans
	return nil
}

func (s *Server) StaticPath() string {
	// 如果路径无效则优雅降级
	if s.staticPath == "" {
		zap.S().Warn("静态资源路径无效，使用默认路径")
		if path, err := os.Getwd(); err == nil {
			return filepath.Join(path, "static")
		}
		return s.config.Server.Static.Root
	}
	return s.staticPath
}

func (s *Server) InitWebServer() *gin.Engine {
	// 设置Gin运行模式
	gin.SetMode(s.config.Server.Mode)

	// 初始化路由器
	// 链路传入配置
	router := route.InitRouter(s.config)

	s.routerEngine = router

	return router
}

// Run 优雅启动应用
func (s *Server) Run(host string, port int) error {
	if s.routerEngine == nil {
		return fmt.Errorf("路由引擎未初始化")
	}

	srv := &http.Server{
		Addr:           fmt.Sprintf("%s:%d", host, port),
		Handler:        s.routerEngine,
		ReadTimeout:    time.Duration(s.config.Server.HTTP.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(s.config.Server.HTTP.WriteTimeout) * time.Second,
		IdleTimeout:    time.Duration(s.config.Server.HTTP.IdleTimeout) * time.Second,
		MaxHeaderBytes: s.config.Server.HTTP.MaxHeaderBytes,
	}

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		// 定义颜色打印器
		greenBold := color.New(color.FgGreen, color.Bold).SprintFunc()
		yellowBold := color.New(color.FgYellow, color.Bold).SprintFunc()
		cyan := color.New(color.FgCyan).SprintFunc()
		magenta := color.New(color.FgMagenta).SprintFunc()

		// 输出ASCII艺术字
		art := "   ____                    __         _   ____  _         _     ___  \n  / ___| __ _  _ __  ___  / _| _   _ | | / ___|(_) _ __  / |   / _ \\ \n | |    / _` || '__|/ _ \\| |_ | | | || || |  _ | || '_ \\ | |  | | | |\n | |___| (_| || |  |  __/|  _|| |_| || || |_| || || | | || | _| |_| |\n  \\____|\\__,_||_|   \\___||_|   \\__,_||_| \\____||_||_| |_||_|(_)\\___/ \n                                                                     "
		fmt.Println(magenta(art))

		// 欢迎信息
		fmt.Printf("欢迎使用 %s %s\n",
			greenBold(s.config.Application.Name),
			yellowBold(s.config.Application.Version),
		)
		fmt.Println("") // 空行分隔

		// 格式化输出服务地址（彩色区分）
		fullAddr := fmt.Sprintf("%s:%d", host, port)
		fmt.Printf("%s\n", cyan("应用名称:"))
		fmt.Printf("  - Local:   %s v%s\n", s.config.Application.Name, s.config.Application.Version)
		fmt.Printf("%s\n", cyan("Server run at:"))
		fmt.Printf("  - Local:   http://localhost:%d\n", port)
		fmt.Printf("%s\n", cyan("Ping run at:"))
		fmt.Printf("  - Local:   http%s%s/ping\n", "://", fullAddr)
		fmt.Printf("%s\n", cyan("Swagger run at:"))
		fmt.Printf("  - Local:   http%s%s/swagger/index.html\n", "://", fullAddr)
		fmt.Println("")

		// 启动前端页面
		err := exec.Command("cmd", "/c", "start", fmt.Sprintf("http%s%s", "://", fullAddr)).Start()
		if err != nil {
			zap.S().Fatal("❌ 自动打开浏览器失败", zap.Error(err))
		}

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			zap.S().Fatal("❌ 服务启动失败", zap.Error(err))
		}
	}()

	<-quit
	zap.S().Info("服务正在关闭...")

	// 设置关闭超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("强制关闭服务: %w", err)
	}

	zap.L().Info("服务已停止")

	return nil
}
