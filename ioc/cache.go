/**
 * Description：
 * FileName：cache.go
 * Author：CJiaの用心
 * Create：2026/3/20 21:03:17
 * Remark：
 */

package ioc

import (
	"context"
	"fmt"
	"github.com/carefuly/careful-gin/config"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// DatabaseRedisConfig 缓存配置
type DatabaseRedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	Database int    `yaml:"database"`
	PoolSize int    `yaml:"pool_size"`
}

// CacheStoreRedisConfig 缓存存储中 Redis 类型的配置
type CacheStoreRedisConfig struct {
	Driver     string `yaml:"driver"`
	Connection string `yaml:"connection"` // 关联 database 中的 redis 连接名
}

// CacheStoreMemoryConfig 内存缓存配置
type CacheStoreMemoryConfig struct {
	Driver  string `yaml:"driver"`
	MaxSize int    `yaml:"max_size"`
}

// CacheStoreFileConfig 文件缓存配置
type CacheStoreFileConfig struct {
	Driver string `yaml:"driver"`
	Path   string `yaml:"path"`
}

// CacheOptions 扩展配置参数
type CacheOptions struct {
	PoolSize       int           // 连接池大小 (默认: 数据库配置的 pool_size → 10)
	MinIdleConn    int           // 最小空闲连接数 (默认: 5)
	MaxRetries     int           // 最大重试次数 (默认: 3)
	ConnectTimeout time.Duration // 连接超时 (默认: 5秒)
	ReadTimeout    time.Duration // 读取超时 (默认: 3秒)
}

// DefaultCacheOptions 默认配置
func DefaultCacheOptions(size int) CacheOptions {
	// 优先使用 database.yaml 中配置的 pool_size，无则用默认值 10
	poolSize := 10
	if size > 0 {
		poolSize = size
	}

	return CacheOptions{
		PoolSize:       poolSize,
		MinIdleConn:    5,
		MaxRetries:     3,
		ConnectTimeout: 5 * time.Second,
		ReadTimeout:    3 * time.Second,
	}
}

// InitCache 初始化缓存
// 从 cache.yaml 获取默认缓存驱动 →
// 关联 database.yaml 中的 redis 连接配置 →
// 初始化 Redis 客户端
func InitCache(config *config.Config) redis.Cmdable {
	// 获取默认缓存驱动
	defaultDriver := config.GlobalConfig.Cache.Default

	// 根据驱动类型初始化对应缓存
	switch defaultDriver {
	case "redis":
		return initRedisCache(config)
	case "memory":
		// TODO: 内存缓存初始化逻辑
		return nil
	case "file":
		// TODO: 文件缓存初始化逻辑
		return nil
	default:
		zap.L().Fatal("不支持的缓存驱动", zap.String("driver", defaultDriver))
		return nil
	}
}

// initRedisCache 初始化Redis缓存
func initRedisCache(config *config.Config) redis.Cmdable {
	// 获取Redis存储配置
	redisStoreConf, ok := config.GlobalConfig.Cache.Stores["redis"]
	if !ok {
		zap.L().Fatal("Redis缓存存储配置不存在")
		return nil
	}

	// 解析connection字段
	storeMap, ok := redisStoreConf.(map[string]interface{})
	if !ok {
		zap.L().Fatal("Redis存储配置格式错误", zap.Any("config", redisStoreConf))
		return nil
	}
	redisConnName, ok := storeMap["connection"].(string)
	if !ok || redisConnName == "" {
		zap.L().Fatal("Redis connection配置未找到或为空")
		return nil
	}

	// 获取数据库中Redis连接配置
	redisDBConfRaw := config.GlobalConfig.Database.Connections.Redis

	// 合并配置并初始化客户端
	opt := DefaultCacheOptions(redisDBConfRaw.PoolSize)
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", redisDBConfRaw.Host, redisDBConfRaw.Port),
		Password:     redisDBConfRaw.Password,
		DB:           redisDBConfRaw.Database,
		PoolSize:     opt.PoolSize,
		MinIdleConns: opt.MinIdleConn,
		MaxRetries:   opt.MaxRetries,
		DialTimeout:  opt.ConnectTimeout,
		ReadTimeout:  opt.ReadTimeout,
	})

	// 健康检查
	ctx, cancel := context.WithTimeout(context.Background(), opt.ConnectTimeout)
	defer cancel()

	if _, err := client.Ping(ctx).Result(); err != nil {
		addr := fmt.Sprintf("%s:%d", redisDBConfRaw.Host, redisDBConfRaw.Port)
		zap.L().Fatal("Redis连接失败",
			zap.String("addr", addr),
			zap.Int("database", redisDBConfRaw.Database),
			zap.Error(err))

		return nil
	}

	// 注册关闭钩子
	registerRedisCleanupHook(client)

	// 日志输出
	addr := fmt.Sprintf("%s:%d", redisDBConfRaw.Host, redisDBConfRaw.Port)
	zap.L().Info("Redis缓存初始化成功",
		zap.String("addr", addr),
		zap.Int("db", redisDBConfRaw.Database),
		zap.String("prefix", config.GlobalConfig.Cache.Prefix),
		zap.Int("pool_size", opt.PoolSize),
	)

	return client
}

// initMemoryCache 初始化内存缓存
func initMemoryCache(config *config.Config) interface{} {
	// TODO: 后续实现内存缓存逻辑
	return nil
	// 示例实现
	// type MemoryCache struct {
	//     data map[string]interface{}
	//     maxSize int
	// }
	// return &MemoryCache{
	//     data: make(map[string]interface{}),
	//     maxSize: getIntFromMap(cacheConfig.Stores["memory"].(map[string]interface{}), "max_size", 1000),
	// }
}

// initFileCache 初始化文件缓存
func initFileCache(config *config.Config) interface{} {
	// TODO: 后续实现文件缓存逻辑
	return nil
	// 示例实现（空壳）：
	// type FileCache struct {
	//     path string
	// }
	// return &FileCache{
	//     path: getStringFromMap(cacheConfig.Stores["file"].(map[string]interface{}), "path", "runtime/cache"),
	// }
}

// 注册Redis连接关闭钩子（监听系统退出信号）
func registerRedisCleanupHook(client *redis.Client) {
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
		<-sigChan

		zap.L().Info("开始关闭Redis连接...")
		if err := client.Close(); err != nil {
			zap.L().Error("关闭Redis连接失败", zap.Error(err))
		} else {
			zap.L().Info("Redis连接已成功关闭")
		}
	}()
}
