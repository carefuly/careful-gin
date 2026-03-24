/**
 * Description：
 * FileName：config.go
 * Author：CJiaの用心
 * Create：2026/3/18 23:07:31
 * Remark：
 */

package ioc

import (
	"fmt"
	"github.com/carefuly/careful-gin/config"
	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// 抽离公共配置
const (
	configDir = "config\\yaml" // 配置文件目录
)

// 配置文件列表
var configFiles = []string{
	"application.yaml",
	"cache.yaml",
	"database.yaml",
	// "filesystem.yaml",
	// "lang.yaml",
	"log.yaml",
	"middleware.yaml",
	// "prometheus.yaml",
	// "route.yaml",
	"server.yaml",
	// "session.yaml",
	// "trace.yaml",
	// "view.yaml",
}

// ConfigManager 配置管理器
type ConfigManager struct {
	Config  *config.Config
	Watcher *fsnotify.Watcher
	Mutex   sync.RWMutex
	// 防抖相关：记录上次重载时间，避免文件修改触发多次重载
	lastReload time.Time
}

// InitConfig 加载配置文件
func InitConfig() *ConfigManager {
	// 初始化配置管理器
	return initLocalConfig()
}

// 初始化本地配置文件
func initLocalConfig() *ConfigManager {
	cm := &ConfigManager{
		Config: &config.Config{
			// 初始化GlobalConfig，避免空指针
			GlobalConfig: config.GlobalConfig{},
		},
		lastReload: time.Now(),
	}

	// 加载所有配置文件
	cm.loadConfig()

	return cm
}

// LoadConfig 加载所有配置文件
func (cm *ConfigManager) loadConfig() {
	// 逐个加载配置文件
	for _, configFile := range configFiles {
		configPath := filepath.Join(configDir, configFile)
		if err := cm.loadConfigFile(configPath); err != nil {
			fmt.Printf("加载配置文件 %s 失败 >>> %v\n", configFile, err)
			// 继续加载其他配置文件
		}
	}

	// 设置默认配置
	cm.setDefaultConfig()
}

// 加载单个配置文件
func (cm *ConfigManager) loadConfigFile(configPath string) error {
	cm.Mutex.Lock()
	defer cm.Mutex.Unlock()

	// 检查文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("配置文件不存在 >>> %s\n", configPath)
	}

	// 读取文件内容
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败 >>> %v\n", err)
	}

	// 解析YAML并合并到全局配置
	var globalConfig config.GlobalConfig
	if err := yaml.Unmarshal(data, &globalConfig); err != nil {
		return fmt.Errorf("解析YAML失败 >>> %v\n", err)
	}

	// 合并配置
	cm.mergeConfig(&globalConfig)

	return nil
}

// 设置默认配置
func (cm *ConfigManager) setDefaultConfig() {
	app := &cm.Config.GlobalConfig.Application

	// 设置Application默认值
	if app.Name == "" {
		app.Name = "CarefulGin"
	}
	if app.Version == "" {
		app.Version = "1.0.0"
	}
	if app.Timezone == "" {
		app.Timezone = "Asia/Shanghai"
	}
	if app.Locale == "" {
		app.Locale = "zh-CN"
	}

	// JWT默认值
	if app.JWT.Secret == "" {
		app.JWT.Secret = "1d0U4dBPGUodEtVe9xpsBrPAuyH1wCVA"
	}
	if app.JWT.Expire == 0 {
		app.JWT.Expire = 3600
	}

	// 分页默认值
	if app.Pagination.PageSize == 0 {
		app.Pagination.PageSize = 20
	}
	if app.Pagination.MaxPageSize == 0 {
		app.Pagination.MaxPageSize = 100
	}

	// 监控默认值
	if !app.Monitoring.PrometheusEnabled {
		app.Monitoring.PrometheusEnabled = true
	}

	// Log默认值
	if cm.Config.GlobalConfig.Log.Default.Format == "" {
		cm.Config.GlobalConfig.Log.Default.Format = "json"
	}
	if cm.Config.GlobalConfig.Log.File.Path == "" {
		cm.Config.GlobalConfig.Log.File.Path = "runtime/log"
	}
	if cm.Config.GlobalConfig.Log.File.Filename == "" {
		cm.Config.GlobalConfig.Log.File.Filename = "system"
	}

	// 设置Prometheus默认配置
	if cm.Config.GlobalConfig.Prometheus.ServiceName == "" {
		cm.Config.GlobalConfig.Prometheus.ServiceName = "careful_gin"
	}
	if cm.Config.GlobalConfig.Prometheus.Path == "" {
		cm.Config.Prometheus.Path = "/metrics"
	}
	if cm.Config.GlobalConfig.Prometheus.Namespace == "" {
		cm.Config.GlobalConfig.Prometheus.Namespace = "app"
	}
	if cm.Config.GlobalConfig.Prometheus.ScrapeInterval == 0 {
		cm.Config.GlobalConfig.Prometheus.ScrapeInterval = 15
	}

	if cm.Config.GlobalConfig.Server.HTTP.Port == 0 {
		cm.Config.GlobalConfig.Server.HTTP.Port = 8080
	}
	if cm.Config.GlobalConfig.Log.Default.Level == "" {
		cm.Config.GlobalConfig.Log.Default.Level = "info"
	}
}

// 合并配置
func (cm *ConfigManager) mergeConfig(globalConfig *config.GlobalConfig) {
	// 使用反射或手动合并配置
	// 这里简化处理，直接覆盖非零值
	if globalConfig.Application.Name != "" {
		cm.Config.Application = globalConfig.Application
	}
	if globalConfig.Cache.Default != "" {
		cm.Config.Cache = globalConfig.Cache
	}
	if globalConfig.Database.Default != "" {
		cm.Config.Database = globalConfig.Database
	}
	if globalConfig.Filesystem.Default != "" {
		cm.Config.Filesystem = globalConfig.Filesystem
	}
	if globalConfig.Lang.Default != "" {
		cm.Config.Lang = globalConfig.Lang
	}
	if globalConfig.Log.Default.Driver != "" {
		cm.Config.Log = globalConfig.Log
	}
	if len(globalConfig.Middleware.Global) > 0 {
		cm.Config.Middleware = globalConfig.Middleware
	}
	if globalConfig.Prometheus.ServiceName != "" {
		cm.Config.Prometheus = globalConfig.Prometheus
	}
	if globalConfig.Route.URL.CacheFile != "" {
		cm.Config.Route = globalConfig.Route
	}
	if globalConfig.Server.HTTP.Port != 0 {
		cm.Config.Server = globalConfig.Server
	}
	if globalConfig.Session.Driver != "" {
		cm.Config.Session = globalConfig.Session
	}
	if globalConfig.Trace.ServiceName != "" {
		cm.Config.Trace = globalConfig.Trace
	}
	if globalConfig.View.Engine != "" {
		cm.Config.View = globalConfig.View
	}
}

// GetConfig 获取当前配置（线程安全）
func (cm *ConfigManager) GetConfig() *config.Config {
	cm.Mutex.RLock()
	defer cm.Mutex.RUnlock()

	// 返回配置的副本以避免并发修改
	configCopy := *cm.Config
	return &configCopy
}

// StartWatching 开始监听配置文件变化（监听整个yaml目录，过滤关心的配置文件）
func (cm *ConfigManager) StartWatching() error {
	// 先检查配置目录是否存在
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		return fmt.Errorf("配置目录不存在 >>> %s\n", configDir)
	}

	// 创建watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("创建文件监听器失败 >>> %v\n", err)
	}

	cm.Watcher = watcher

	// 监听整个配置目录（推荐）：无需逐个添加文件，新增配置文件也能监听
	if err := watcher.Add(configDir); err != nil {
		_ = watcher.Close() // 失败时关闭watcher
		return fmt.Errorf("添加配置目录监听失败 >>> %v\n", err)
	}

	// 启动监听协程
	go cm.watchConfigFile()

	fmt.Printf("开始监听配置目录变化 >>> %s (监听文件: %v)\n", configDir, configFiles)
	return nil
}

// watchConfigFile 监听配置文件变化（处理多文件、防抖、重新加载）
func (cm *ConfigManager) watchConfigFile() {
	// 定义防抖时间：500ms内多次修改只触发一次重载
	const debounceDuration = 500 * time.Millisecond

	for {
		select {
		case event, ok := <-cm.Watcher.Events:
			if !ok {
				fmt.Println("配置文件监听器已关闭")
				return
			}

			// 过滤事件类型：只处理 写入/修改/重命名 事件（Write/Create/Rename）
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) == 0 {
				continue
			}

			// 过滤文件：只处理我们关心的配置文件（configFiles列表中的）
			fileName := filepath.Base(event.Name)
			isConcernedFile := false
			for _, cf := range configFiles {
				if cf == fileName {
					isConcernedFile = true
					break
				}
			}
			if !isConcernedFile {
				continue
			}

			// 防抖处理：避免短时间内多次触发重载
			now := time.Now()
			if now.Sub(cm.lastReload) < debounceDuration {
				fmt.Printf("配置文件 %s 变化，但触发防抖机制，跳过本次重载\n", fileName)
				continue
			}
			cm.lastReload = now

			// 重新加载所有配置
			fmt.Printf("检测到配置文件变化 >>> %s，开始重新加载配置\n", event.Name)
			// 加载所有配置文件
			cm.loadConfig()

		case err, ok := <-cm.Watcher.Errors:
			if !ok {
				fmt.Println("配置文件监听器错误通道已关闭")
				return
			}
			fmt.Println("配置文件监听错误", "error", err)
		}
	}
}

// StopWatching 停止监听配置文件变化
func (cm *ConfigManager) StopWatching() {
	if cm.Watcher != nil {
		err := cm.Watcher.Close()
		if err != nil {
			fmt.Println("关闭配置文件监听器失败", "error", err)
			return
		}
		fmt.Printf("已停止监听配置目录: %s\n", configDir)
		cm.Watcher = nil // 置空，避免重复关闭
	}
}
