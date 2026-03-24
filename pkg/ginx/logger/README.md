# Zap 日志工具包

基于 Uber Zap 封装的高性能日志工具，支持彩色控制台输出、日志轮转、多场景日志封装（API/数据库/性能监控等），适配开发/测试/生产环境。

## 功能特性

- ✅ 多环境适配：开发（彩色控制台）、测试（简洁输出）、生产（JSON格式+日志轮转）
- ✅ 丰富的日志类型：普通日志、成功/警告/错误日志、进度日志、性能监控、内存监控、API/数据库专用日志
- ✅ 动态配置：支持运行时修改日志级别、手动触发日志轮转
- ✅ 彩色输出：不同级别日志区分颜色，提升调试效率
- ✅ 日志轮转：基于文件大小/保留天数/备份数量自动轮转，支持压缩

## 快速开始

### 1. 初始化日志

#### 开发环境初始化（彩色控制台输出）

```go
package main

// import (
// 	"go.uber.org/zap"
// 	"your-project-path/logger"
// )
// 
// func main() {
// 	// 快速创建开发环境日志器
// 	devLogger := logger.NewDevelopmentLogger()
// 	defer devLogger.Close()
// 
// 	// 替换全局日志器（可选）
// 	zap.ReplaceGlobals(devLogger.Logger)
// 
// 	// 使用全局日志器
// 	zap.L().Info("开发环境日志初始化完成")
// }

```

### 生产环境初始化（JSON 格式 + 文件轮转）

```go
package main

// import (
// 	"go.uber.org/zap"
// 	"your-project-path/logger"
// )
// 
// func main() {
// 	// 创建生产环境日志器（JSON格式，文件轮转）
// 	prodLogger := logger.NewProductionLogger("./logs/app.log")
// 	defer prodLogger.Close()
// 
// 	// 替换全局日志器
// 	zap.ReplaceGlobals(prodLogger.Logger)
// 
// 	// 使用全局日志器
// 	zap.L().Info("生产环境日志初始化完成")
// }

```

### 自定义配置初始化

```go
package main

// import (
//     "your-project-path/logger"
//     "go.uber.org/zap/zapcore"
// )
// 
// func main() {
//     // 自定义日志配置
//     customCfg := &logger.LogConfig{
//         Encoding:     logger.EncodingConsole,   // 控制台格式
//         OutputPath:   "./logs/custom.log",      // 文件输出路径（替换为 logger.OutputStdout 则输出到控制台）
//         Level:        zapcore.InfoLevel,        // 日志级别
//         ColorOutput:  true,                     // 启用彩色输出
//         EnableCaller: true,                     // 记录调用位置
//         Rotation: &logger.RotationConfig{
//             MaxSizeMB:  10,     // 单个文件最大10MB
//             MaxBackups: 5,      // 保留5个备份文件
//             MaxAgeDays: 7,      // 保留7天
//             Compress:   true,   // 压缩旧日志
//         },
//     }
// 
//     // 创建自定义日志器
//     customLogger := logger.NewLogger(customCfg)
//     defer customLogger.Close()
// 
//     // 创建日志辅助工具（扩展日志类型）
//     logHelper := logger.NewLogHelper(customLogger.Logger)
//     logHelper.Success("自定义日志器初始化成功")
// }
```

### 2. 核心 API 使用

#### 2.1 zap.L () 和 zap.S () 说明

|    方法     |                           作用                            |      使用场景      |
|:---------:|:-------------------------------------------------------:|:--------------:|
| `zap.L()` | 获取全局 `*zap.Logger` 实例，支持完整日志方法（Info/Warn/Error/Fatal 等） | 绝大多数业务场景（推荐使用） |
| `zap.S()` |    获取全局 `*zap.SugaredLogger` 实例，支持格式化字符串（printf 风格）     | 简单日志 / 临时调试场景  |

#### 2.2 zap.L () 完整方法列表

|          方法           |   级别   |            作用             |                                             使用示例                                              |
|:---------------------:|:------:|:-------------------------:|:---------------------------------------------------------------------------------------------:|
| `Debug(msg, fields)`  | Debug  |        调试信息（开发环境）         |          `zap.L().Debug("用户请求参数", zap.String("uid", "123"), zap.Any("params", req))`          |
|  `Info(msg, fields)`  |  Info  |      普通信息（生产环境核心流程）       |                 `zap.L().Info("订单创建成功", zap.String("order_id", "OD123456"))`                  |
|  `Warn(msg, fields)`  |  Warn  |      警告信息（非致命错误，需关注）      | `zap.L().Warn("接口响应超时", zap.String("url", "/api/user"), zap.Duration("cost", 2*time.Second))` |
| `Error(msg, fields)`  | Error  |        错误信息（可恢复错误）        |     `zap.L().Error("数据库查询失败", zap.Error(err), zap.String("sql", "SELECT * FROM users"))`      |
| `Panic(msg, fields)`  | Panic  |   严重错误（触发 panic，进程不退出）    |                          `zap.L().Panic("配置文件加载失败", zap.Error(err))`                          |
| `Fatal(msg, fields)`  | Fatal  | 致命错误（触发 os.Exit (1)，进程退出） |                          `zap.L().Fatal("数据库连接失败", zap.Error(err))`                           |
| `DPanic(msg, fields)` | DPanic |   开发环境 Panic，生产环境 Error   |                  `zap.L().DPanic("非法参数传入", zap.String("param", "invalid"))`                   |
|    `With(fields)`     |   -    |       创建带固定字段的子日志器        |        `userLogger := zap.L().With(zap.String("uid", "123")); userLogger.Info("用户操作")`        |
|       `Sync()`        |   -    |     同步日志缓冲区（确保日志写入磁盘）     |                                    `defer zap.L().Sync()`                                     |

#### 2.3 zap.S () 完整方法列表

|           方法            |   级别   |      作用       |                                     使用示例                                      |
|:-----------------------:|:------:|:-------------:|:-----------------------------------------------------------------------------:|
| `Debugf(format, args)`  | Debug  |    格式化调试日志    |            `zap.S().Debugf("用户[%s]请求路径: %s", "123", "/api/user")`             |
|  `Infof(format, args)`  |  Info  |    格式化普通日志    |              `zap.S().Infof("订单[%s]金额: %.2f", "OD123456", 99.9)`              |
|  `Warnf(format, args)`  |  Warn  |    格式化警告日志    |            `zap.S().Warnf("接口超时: %s, 耗时: %dms", "/api/pay", 500)`             |
| `Errorf(format, args)`  | Error  |    格式化错误日志    |       `zap.S().Errorf("查询失败: %v, sql: %s", err, "SELECT * FROM users")`       |
| `Panicf(format, args)`  | Panic  | 格式化 Panic 日志  |                      `zap.S().Panicf("配置加载失败: %v", err)`                      |
| `Fatalf(format, args)`  | Fatal  | 格式化 Fatal 日志  |                     `zap.S().Fatalf("数据库连接失败: %v", err)`                      |
| `DPanicf(format, args)` | DPanic | 格式化 DPanic 日志 |                   `zap.S().DPanicf("非法参数: %s", "invalid")`                    |
|      `With(args)`       |   -    | 带固定字段的格式化日志器  | `userSugar := zap.S().With("uid", "123"); userSugar.Infof("操作: %s", "login")` |

### 3. 扩展日志类型（LogHelper）

基于 `LogHelper` 封装的场景化日志，简化通用场景的日志编写：

#### 3.1 成功 / 警告 / 错误日志

```go
// 创建LogHelper
helper := logger.NewLogHelper(zap.L())

// 成功日志（绿色+✅图标）
helper.Success("数据同步完成", zap.Int("count", 100))

// 警告日志（黄色+⚠️图标）
helper.Warning("磁盘空间不足", zap.String("path", "/data"), zap.Float64("usage", 90.5))

// 错误日志（红色+❌图标，自动附加error字段）
err := fmt.Errorf("查询失败")
helper.Error("用户信息查询失败", err, zap.String("uid", "123"))

// 致命错误日志（红色背景+💀图标，触发os.Exit(1)）
helper.Fatal("配置文件解析失败", err)
```

#### 3.2 进度日志

```go
// 蓝色+🔄图标，自动计算进度百分比
total := 1000
for i := 0; i <= total; i += 100 {
helper.Progress("数据导入中", i, total)
// 输出示例：🔄 数据导入中 [100/1000] 10.0%
}
```

### 3.3 性能监控日志

```go
// 根据耗时自动区分颜色（<100ms绿色/100-500ms黄色/>500ms红色）
start := time.Now()
// 模拟业务操作
time.Sleep(200 * time.Millisecond)
helper.Performance("用户列表查询", time.Since(start))
// 输出示例：⚡ 用户列表查询 耗时: 200ms
```

### 3.4 内存监控日志

```go
// 紫色+💾图标，输出当前内存使用情况
helper.Memory("批量处理完成")
// 输出包含：Alloc(当前分配内存)、TotalAlloc(总分配内存)、Sys(系统分配内存)、NumGC(GC次数)
```

### 3.5 API 接口日志

```go
// 根据状态码自动区分颜色（2xx绿色/3xx黄色/4xx/5xx红色）
helper.API("POST", "/api/order", 200, 150*time.Millisecond, zap.String("order_id", "OD123456"))
// 输出示例：✅ POST /api/order [200] 150ms
```

### 3.6 数据库操作日志

```go
// 根据耗时自动区分颜色（<50ms绿色/50-200ms黄色/>200ms红色）
helper.Database("INSERT", "users", 1, 80*time.Millisecond)
// 输出示例：⚡ DB INSERT [users] 影响行数: 1, 耗时: 80ms
```

### 3.7 函数执行时间监控

```go
// 自动计算函数执行时间并输出性能日志
helper.TimerFunc("数据处理", func () {
// 模拟业务逻辑
time.Sleep(300 * time.Millisecond)
})
```

### 3.7 函数执行时间监控

```go
// 自动计算函数执行时间并输出性能日志
helper.TimerFunc("数据处理", func () {
// 模拟业务逻辑
time.Sleep(300 * time.Millisecond)
})
```

### 3.8 日志分隔符

```go
// 输出分隔线，便于区分不同日志段落
helper.Separator("用户模块初始化")
// 输出示例：================================================== 用户模块初始化 ==================================================
```

### 4. 高级功能

### 4.1 动态修改日志级别
```go
// 获取当前日志器
customLogger := logger.NewDevelopmentLogger()

// 动态修改为Warn级别（仅输出Warn及以上日志）
customLogger.SetLevel(logger.WarnLevel)

// 获取当前日志级别
currentLevel := customLogger.GetLevel()
zap.L().Info("当前日志级别", zap.String("level", currentLevel.String()))
```

### 4.2 手动触发日志轮转
```go
// 仅文件日志有效
prodLogger := logger.NewProductionLogger("./logs/app.log")
if err := prodLogger.Rotate(); err != nil {
    zap.L().Error("手动轮转日志失败", zap.Error(err))
}
```

### 4.3 动态日志路径
```go
// 使用内置简化版动态路径（按日期生成日志文件）
dynamicPathFn := logger.SimpleDynamicPath("./logs")
customCfg := &logger.LogConfig{
    Encoding:      logger.EncodingJSON,
    DynamicPathFn: dynamicPathFn, // 自动生成 ./logs/2026-03-21.log
    Level:         logger.InfoLevel,
}
customLogger := logger.NewLogger(customCfg)
```

### 5. 日志级别说明

| 级别  | 优先级 |                   适用场景                   |
| :---: | :----: | :------------------------------------------: |
| Debug |  最低  |       开发调试，详细的流程 / 参数信息        |
| Info  |   低   |   正常业务流程记录（如接口调用、数据变更）   |
| Warn  |   中   | 非致命异常（如超时、参数不合法、磁盘满 80%） |
| Error |   高   | 可恢复错误（如数据库查询失败、接口调用失败） |
| Panic |  较高  |      严重错误（触发 panic，需紧急处理）      |
| Fatal |  最高  |     致命错误（进程退出，如配置加载失败）     |

### 6. 注意事项

1. 生产环境建议使用 `NewProductionLogger`，日志格式为 JSON，便于日志收集系统（如 ELK）解析；
2. 所有日志器使用后需调用 `Close()` 或 `Sync()`，确保缓冲区日志写入磁盘；
3. 避免在高频循环中使用 `zap.S()`（SugaredLogger），性能低于 `zap.L()`；
4. 日志字段建议使用语义化命名（如 `uid`/`order_id`/`duration`），便于日志分析；
5. 若需同时输出控制台 + 文件，需自行扩展 `createWriteSyncer` 方法，添加多输出目标逻辑。
