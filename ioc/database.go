/**
 * Description：
 * FileName：database.go
 * Author：CJiaの用心
 * Create：2026/3/20 23:17:03
 * Remark：
 */

package ioc

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/carefuly/careful-gin/config"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type DbPool config.Database

// GORMInstance GORM实例封装
type GORMInstance struct {
	DB       *gorm.DB // GORM连接实例
	Name     string   // 实例名 - careful/test
	Driver   string   // 驱动类型 - mysql/pgsql/sqlite
	Database string   // 数据库名
	DSN      string   // 连接字符串
}

// GORMInstances 全局GORM实例映射 - key: 驱动_实例名 mysql_careful
var GORMInstances = make(map[string]*GORMInstance)

func InitDbPool(config *config.Config) *DbPool {
	pool := &DbPool{}

	// 获取默认驱动
	defaultDriver := config.GlobalConfig.Database.Default

	// 根据默认驱动初始化对应数据库
	switch defaultDriver {
	case "mysql":
		pool.initMySQLWithGORM(config)
		return pool
	case "pgsql":
		// TODO: PGSQL初始化逻辑
		return pool
	case "sqlite":
		// TODO: SQLite初始化逻辑
		return pool
	default:
		err := fmt.Errorf("不支持的数据库驱动: %s", defaultDriver)
		zap.L().Fatal(err.Error())
		return pool
	}
}

// initMySQL 初始化MySQL
func (p *DbPool) initMySQLWithGORM(config *config.Config) {
	// 遍历所有MySQL实例
	for instanceName, detail := range config.GlobalConfig.Database.Connections.Mysql {
		// 跳过空配置
		if detail.Driver == "" {
			zap.L().Warn("MySQL实例配置为空", zap.String("instance", instanceName))
			continue
		}

		// 构建DSN
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
			detail.Username,
			detail.Password,
			detail.Host,
			detail.Port,
			detail.Database,
			detail.Charset,
		)

		// 配置GORM日志
		logConfig := logger.New(
			// 自定义日志输出
			zap.NewStdLog(zap.L()),
			logger.Config{
				SlowThreshold:             time.Second, // 慢SQL阈值
				LogLevel:                  logger.Info, // 日志级别
				IgnoreRecordNotFoundError: true,        // 忽略RecordNotFound错误
				Colorful:                  true,        // 开启彩色日志
			},
		)

		// GORM全局配置
		gormConfig := &gorm.Config{
			Logger: logConfig,
			NamingStrategy: schema.NamingStrategy{
				TablePrefix:   detail.TablePrefix, // 表前缀
				SingularTable: true,               // 禁用表名复数
			},
			SkipDefaultTransaction: true, // 跳过默认事务
		}

		// 初始化GORM连接
		db, err := gorm.Open(mysql.Open(dsn), gormConfig)
		if err != nil {
			zap.L().Fatal("GORM连接MySQL失败",
				zap.String("instance", instanceName),
				zap.String("database", detail.Database),
				zap.Error(err))
			return
		}

		// 获取底层sql.DB配置连接池
		sqlDB, err := db.DB()
		if err != nil {
			zap.L().Fatal("获取SQL DB失败",
				zap.String("instance", instanceName),
				zap.Error(err))
			return
		}

		// 设置连接池参数
		sqlDB.SetMaxOpenConns(detail.Pool.MaxOpen)
		sqlDB.SetMaxIdleConns(detail.Pool.MaxIdle)
		sqlDB.SetConnMaxLifetime(time.Duration(detail.Pool.MaxLifetime) * time.Second)
		sqlDB.SetConnMaxIdleTime(30 * time.Minute) // 空闲连接超时

		// 健康检查
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(detail.Timeout.Connect)*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			zap.L().Fatal("MySQL健康检查失败",
				zap.String("instance", instanceName),
				zap.Error(err))
			return
		}

		// 封装实例并加入全局映射
		instanceKey := fmt.Sprintf("mysql_%s", instanceName)
		GORMInstances[instanceKey] = &GORMInstance{
			DB:       db,
			Name:     instanceName,
			Driver:   detail.Driver,
			Database: detail.Database,
			DSN:      dsn,
		}

		registerGORMCloseHook(instanceKey, sqlDB)

		zap.L().Info("MySQL GORM实例初始化成功",
			zap.String("instance", instanceName),
			zap.String("database", detail.Database),
			zap.String("addr", fmt.Sprintf("%s:%d", detail.Host, detail.Port)),
			zap.Int("max_open", detail.Pool.MaxOpen),
		)
	}
	// 赋值数据库
	p.Careful = GORMInstances["mysql_careful"].DB
}

// registerGORMCloseHook 注册GORM连接关闭钩子
func registerGORMCloseHook(instanceKey string, sqlDB *sql.DB) {
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
		<-sigChan

		zap.L().Info("开始关闭GORM数据库连接", zap.String("instance", instanceKey))
		if err := sqlDB.Close(); err != nil {
			zap.L().Error("关闭GORM连接失败",
				zap.String("instance", instanceKey),
				zap.Error(err))
		} else {
			zap.L().Info("GORM连接已关闭", zap.String("instance", instanceKey))
		}
	}()
}
