/**
 * Description：
 * FileName：config.go
 * Author：CJiaの用心
 * Create：2026/3/18 22:29:45
 * Remark：
 */

package config

import (
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// GlobalConfig 全局配置结构
type GlobalConfig struct {
	Application ApplicationConfig `yaml:"application"`
	Cache       CacheConfig       `yaml:"cache"`
	Database    DatabaseConfig    `yaml:"database"`
	Filesystem  FilesystemConfig  `yaml:"filesystem"`
	Lang        LangConfig        `yaml:"lang"`
	Log         LogConfig         `yaml:"log"`
	Middleware  MiddlewareConfig  `yaml:"middleware"`
	Prometheus  PrometheusConfig  `yaml:"prometheus"`
	Route       RouteConfig       `yaml:"route"`
	Server      ServerConfig      `yaml:"server"`
	Session     SessionConfig     `yaml:"session"`
	Trace       TraceConfig       `yaml:"trace"`
	View        ViewConfig        `yaml:"view"`
}

// ApplicationConfig 应用配置
type ApplicationConfig struct {
	Name     string `yaml:"name"`
	Version  string `yaml:"version"`
	Debug    bool   `yaml:"debug"`
	Timezone string `yaml:"timezone"`
	Locale   string `yaml:"locale"`
	JWT      struct {
		Secret string `yaml:"secret"`
		Expire int    `yaml:"expire"`
	} `yaml:"jwt"`
	Pagination struct {
		PageSize    int `yaml:"page_size"`
		MaxPageSize int `yaml:"max_page_size"`
	} `yaml:"pagination"`
	Monitoring struct {
		PrometheusEnabled bool `yaml:"prometheus_enabled"`
	} `yaml:"monitoring"`
}

// CacheConfig 缓存配置
type CacheConfig struct {
	Default string                 `yaml:"default"`
	Prefix  string                 `yaml:"prefix"`
	Stores  map[string]interface{} `yaml:"stores"`
	Tags    struct {
		Enabled   bool   `yaml:"enabled"`
		Separator string `yaml:"separator"`
	} `yaml:"tags"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Default     string `yaml:"default"`
	Connections struct {
		Mysql map[string]DatabaseDetail `yaml:"mysql"`
		Pgsql map[string]struct {
			Driver      string `yaml:"driver"`
			Host        string `yaml:"host"`
			Port        int    `yaml:"port"`
			Username    string `yaml:"username"`
			Password    string `yaml:"password"`
			Database    string `yaml:"database"`
			SslMode     string `yaml:"ssl_mode"`
			TablePrefix string `yaml:"table_prefix"`
		} `yaml:"pgsql"`
		Sqlite struct {
			Driver      string `yaml:"driver"`
			Database    string `yaml:"database"`
			TablePrefix string `yaml:"table_prefix"`
		} `yaml:"sqlite"`
		Redis struct {
			Driver   string `yaml:"driver"`
			Host     string `yaml:"host"`
			Port     int    `yaml:"port"`
			Password string `yaml:"password"`
			Database int    `yaml:"database"`
			PoolSize int    `yaml:"pool_size"`
		} `yaml:"redis"`
	} `yaml:"connections"`
}

// DatabaseDetail MySQL数据库配置
type DatabaseDetail struct {
	Driver      string `yaml:"driver"`
	Host        string `yaml:"host"`
	Port        int    `yaml:"port"`
	Username    string `yaml:"username"`
	Password    string `yaml:"password"`
	Database    string `yaml:"database"`
	Charset     string `yaml:"charset"`
	Collation   string `yaml:"collation"`
	TablePrefix string `yaml:"table_prefix"`
	// 每个实例独立的连接池/超时配置
	Pool struct {
		MaxOpen     int `yaml:"max_open"`
		MaxIdle     int `yaml:"max_idle"`
		MaxLifetime int `yaml:"max_lifetime"`
	} `yaml:"pool"`
	Timeout struct {
		Connect int `yaml:"connect"`
		Read    int `yaml:"read"`
		Write   int `yaml:"write"`
	} `yaml:"timeout"`
}

// FilesystemConfig 文件系统配置
type FilesystemConfig struct {
	Default string                 `yaml:"default"`
	Disks   map[string]interface{} `yaml:"disks"`
	Upload  struct {
		MaxSize      int                 `yaml:"max_size"`
		AllowedTypes map[string][]string `yaml:"allowed_types"`
	} `yaml:"upload"`
}

// LangConfig 多语言配置
type LangConfig struct {
	Default   string   `yaml:"default"`
	Supported []string `yaml:"supported"`
	Path      string   `yaml:"path"`
	Detection struct {
		Order    []string `yaml:"order"`
		UrlParam string   `yaml:"url_param"`
		Cookie   struct {
			Name   string `yaml:"name"`
			Expire int    `yaml:"expire"`
		} `yaml:"cookie"`
	} `yaml:"detection"`
	Fallback struct {
		Enabled  bool   `yaml:"enabled"`
		Language string `yaml:"language"`
	} `yaml:"fallback"`
}

// LogConfig 日志配置
type LogConfig struct {
	Default struct {
		Driver string `yaml:"driver"`
		Level  string `yaml:"level"`
		Format string `yaml:"format"`
	} `yaml:"default"`
	File struct {
		Path         string `yaml:"path"`
		Filename     string `yaml:"filename"`
		MaxAge       int    `yaml:"max_age"`       // 保存天数
		RotationTime int    `yaml:"rotation_time"` // 切割时间间隔（小时）
		MaxSize      int    `yaml:"max_size"`      // 单个文件最大大小（MB）
		Compress     bool   `yaml:"compress"`      // 是否压缩旧文件
	} `yaml:"file"`
	Console struct {
		Color bool `yaml:"color"`
	} `yaml:"console"`
	Channels struct {
		Access struct {
			Driver   string `yaml:"driver"`
			Level    string `yaml:"level"`
			Filename string `yaml:"filename"`
			Format   string `yaml:"format"`
		} `yaml:"access"`
		Error struct {
			Driver   string `yaml:"driver"`
			Level    string `yaml:"level"`
			Filename string `yaml:"filename"`
			Format   string `yaml:"format"`
		} `yaml:"error"`
		SQL struct {
			Driver   string `yaml:"driver"`
			Level    string `yaml:"level"`
			Filename string `yaml:"filename"`
			Format   string `yaml:"format"`
			Enabled  bool   `yaml:"enabled"` // 是否启用SQL日志
		} `yaml:"sql"`
		Business struct {
			Driver   string `yaml:"driver"`
			Level    string `yaml:"level"`
			Filename string `yaml:"filename"`
			Format   string `yaml:"format"`
		} `yaml:"business"`
	} `yaml:"channels"`
}

// MiddlewareConfig 中间件配置
type MiddlewareConfig struct {
	Global []string               `yaml:"global"`
	Groups map[string][]string    `yaml:"groups"`
	Config map[string]interface{} `yaml:"config"`
}

// CorsConfig 跨域配置
type CorsConfig struct {
	AllowOrigins     []string `yaml:"allow_origins"`
	AllowMethods     []string `yaml:"allow_methods"`
	AllowHeaders     []string `yaml:"allow_headers"`
	ExposeHeaders    []string `yaml:"expose_headers"`
	AllowCredentials bool     `yaml:"allow_credentials"`
	MaxAge           int      `yaml:"max_age"` // 秒
}

// RateLimitConfig 频率限制配置
type RateLimitConfig struct {
	RequestsPerMinute int `yaml:"requests_per_minute"`
	RequestsPerHour   int `yaml:"requests_per_hour"`
	RequestsPerDay    int `yaml:"requests_per_day"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	JWT struct {
		Header string `yaml:"header"`
		Prefix string `yaml:"prefix"`
	} `yaml:"jwt"`
}

// ThrottleConfig 节流配置
type ThrottleConfig struct {
	API   int `yaml:"api"`
	Login int `yaml:"login"`
}

// PrometheusConfig Prometheus监控配置
type PrometheusConfig struct {
	Enabled        bool                   `yaml:"enabled"`
	Path           string                 `yaml:"path"`
	Port           int                    `yaml:"port"`
	ServiceName    string                 `yaml:"service_name"`
	Namespace      string                 `yaml:"namespace"`
	Labels         map[string]string      `yaml:"labels"`
	Metrics        PrometheusMetricConfig `yaml:"metrics"`
	ScrapeInterval int                    `yaml:"scrape_interval"`
	Auth           struct {
		Enabled  bool   `yaml:"enabled"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"auth"`
}

// PrometheusMetricConfig Prometheus指标配置
type PrometheusMetricConfig struct {
	HTTP struct {
		Enabled         bool   `yaml:"enabled"`
		RequestsTotal   string `yaml:"requests_total"`
		RequestDuration string `yaml:"request_duration"`
		RequestSize     string `yaml:"request_size"`
		ResponseSize    string `yaml:"response_size"`
		IncludePath     bool   `yaml:"include_path"`
	} `yaml:"http"`
	System struct {
		Enabled          bool   `yaml:"enabled"`
		CPUUsage         string `yaml:"cpu_usage"`
		MemoryUsage      string `yaml:"memory_usage"`
		ProcessStartTime string `yaml:"process_start_time"`
	} `yaml:"system"`
	Business struct {
		Enabled         bool   `yaml:"enabled"`
		CounterPrefix   string `yaml:"counter_prefix"`
		HistogramPrefix string `yaml:"histogram_prefix"`
		GaugePrefix     string `yaml:"gauge_prefix"`
	} `yaml:"business"`
}

// RouteConfig 路由配置
type RouteConfig struct {
	URL struct {
		Cache     bool   `yaml:"cache"`
		CacheFile string `yaml:"cache_file"`
	} `yaml:"url"`
	Prefix     map[string]string `yaml:"prefix"`
	Domain     map[string]string `yaml:"domain"`
	Parameters struct {
		Patterns map[string]string `yaml:"patterns"`
	} `yaml:"parameters"`
	Groups map[string][]string `yaml:"groups"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	HTTP struct {
		Host           string `yaml:"host"`
		Port           int    `yaml:"port"`
		ReadTimeout    int    `yaml:"read_timeout"`
		WriteTimeout   int    `yaml:"write_timeout"`
		IdleTimeout    int    `yaml:"idle_timeout"`
		MaxHeaderBytes int    `yaml:"max_header_bytes"`
	} `yaml:"http"`
	HTTPS struct {
		Enabled  bool   `yaml:"enabled"`
		Port     int    `yaml:"port"`
		CertFile string `yaml:"cert_file"`
		KeyFile  string `yaml:"key_file"`
	} `yaml:"https"`
	Mode   string `yaml:"mode"`
	Static struct {
		Path string `yaml:"path"`
		Root string `yaml:"root"`
	} `yaml:"static"`
	Upload struct {
		MaxSize      int      `yaml:"max_size"`
		AllowedTypes []string `yaml:"allowed_types"`
		Path         string   `yaml:"path"`
	} `yaml:"upload"`
}

// SessionConfig Session配置
type SessionConfig struct {
	Driver        string `yaml:"driver"`
	Name          string `yaml:"name"`
	Lifetime      int    `yaml:"lifetime"`
	ExpireOnClose bool   `yaml:"expire_on_close"`
	Encrypt       bool   `yaml:"encrypt"`
	File          struct {
		Path string `yaml:"path"`
	} `yaml:"file"`
	Redis struct {
		Connection string `yaml:"connection"`
	} `yaml:"redis"`
	Database struct {
		Table      string `yaml:"table"`
		Connection string `yaml:"connection"`
	} `yaml:"database"`
	Cookie struct {
		Path     string `yaml:"path"`
		Domain   string `yaml:"domain"`
		Secure   bool   `yaml:"secure"`
		HttpOnly bool   `yaml:"http_only"`
		SameSite string `yaml:"same_site"`
	} `yaml:"cookie"`
}

// TraceConfig 链路追踪配置
type TraceConfig struct {
	Enabled     bool    `yaml:"enabled"`
	Driver      string  `yaml:"driver"`
	ServiceName string  `yaml:"service_name"`
	SampleRate  float64 `yaml:"sample_rate"`
	Jaeger      struct {
		AgentHost    string `yaml:"agent_host"`
		AgentPort    int    `yaml:"agent_port"`
		CollectorUrl string `yaml:"collector_url"`
		Username     string `yaml:"username"`
		Password     string `yaml:"password"`
	} `yaml:"jaeger"`
	Zipkin struct {
		Endpoint string `yaml:"endpoint"`
	} `yaml:"zipkin"`
	Otel struct {
		Endpoint string `yaml:"endpoint"`
		UseGrpc  bool   `yaml:"use_grpc"`
	} `yaml:"otel"`
	Tags       map[string]string `yaml:"tags"`
	Operations []string          `yaml:"operations"`
}

// ViewConfig 视图配置
type ViewConfig struct {
	Engine    string   `yaml:"engine"`
	Paths     []string `yaml:"paths"`
	Extension string   `yaml:"extension"`
	Compile   struct {
		Cache     bool   `yaml:"cache"`
		CachePath string `yaml:"cache_path"`
	} `yaml:"compile"`
	Assets struct {
		Version string `yaml:"version"`
		CssPath string `yaml:"css_path"`
		JsPath  string `yaml:"js_path"`
		ImgPath string `yaml:"img_path"`
	} `yaml:"assets"`
	Globals map[string]interface{} `yaml:"globals"`
	Helpers struct {
		Builtin bool `yaml:"builtin"`
	} `yaml:"helpers"`
}

// ------------------------------------

// Database 数据库配置
type Database struct {
	Careful *gorm.DB
}

// Config 依赖配置
type Config struct {
	GlobalConfig

	// 系统使用配置
	LoGrusLogger *logrus.Logger
	ZapLogger    *zap.Logger
	// 数据
	Db Database
	// 缓存
	Redis redis.Cmdable
}
