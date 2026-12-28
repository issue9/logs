# logs
[![Go](https://github.com/issue9/logs/actions/workflows/go.yml/badge.svg)](https://github.com/issue9/logs/actions/workflows/go.yml)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/issue9/logs/v8)](https://pkg.go.dev/github.com/issue9/logs/v8)
![Go version](https://img.shields.io/github/go-mod/go-version/issue9/logs)
[![codecov](https://codecov.io/gh/issue9/logs/branch/master/graph/badge.svg)](https://codecov.io/gh/issue9/logs)

高性能日志库

```text
goos: linux
goarch: amd64
pkg: github.com/issue9/logs/logsbenchmarks
cpu: Intel(R) Core(TM) i5-5257U CPU @ 2.70GHz
BenchmarkDisabledWithoutFields/logs-4   	572065077	         2.086 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledWithoutFields/Zap-4    	289637150	         4.073 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledWithoutFields/rs/zerolog-4         	522927386	         2.269 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledAccumulatedContext/logs-4          	574969024	         2.043 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledAccumulatedContext/Zap-4           	287069026	         4.101 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledAccumulatedContext/rs/zerolog-4    	509664614	         2.273 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledAddingFields/logs-4                	 1766737	       622.7 ns/op	     752 B/op	       9 allocs/op
BenchmarkDisabledAddingFields/Zap-4                 	 2807064	       405.9 ns/op	     800 B/op	       5 allocs/op
BenchmarkDisabledAddingFields/rs/zerolog-4          	23638039	        50.22 ns/op	      24 B/op	       1 allocs/op
BenchmarkWithoutFields/logs-4                       	 7374664	       156.7 ns/op	      24 B/op	       1 allocs/op
BenchmarkWithoutFields/Zap-4                        	 5131052	       232.0 ns/op	       0 B/op	       0 allocs/op
BenchmarkWithoutFields/rs/zerolog-4                 	 8049418	       147.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkAccumulatedContext/logs-4                  	 5877100	       203.1 ns/op	      24 B/op	       1 allocs/op
BenchmarkAccumulatedContext/Zap-4                   	 4941817	       244.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkAccumulatedContext/rs/zerolog-4            	 7215954	       178.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkAddingFields/logs-4                        	  504372	      2319 ns/op	     825 B/op	      13 allocs/op
BenchmarkAddingFields/Zap-4                         	  441094	      2653 ns/op	     801 B/op	       5 allocs/op
BenchmarkAddingFields/rs/zerolog-4                  	  464238	      2205 ns/op	     184 B/op	      11 allocs/op
```

## 使用

```go
import (
	"os"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
)

l := logs.New(
	handlers.NewText(os.Stdout),
	logs.WithLevels(logs.AllLevels()...), // 不指定表示禁用所有级别
)
defer l.Free()

l.INFO().Print("服务已启动")
l.DEBUG().Printf("监听端口：%d", 8080)
l.ERROR().String("something wrong")
```

输出：

```text
[INFO] 服务已启动
[DBUG] 监听端口：8080
[ERRO] something wrong
```

`logs.New` 的第一个参数是 `Handler`，决定日志写到哪里、以什么格式写；第二个参数是全局选项。
其中 `WithLevels` 用来指定需要启用的级别，**不指定则所有级别都被禁用**。
库内置 6 个级别，从低到高为 `INFO`、`TRACE`、`DEBUG`、`WARN`、`ERROR`、`FATAL`，分别对应 `l.INFO()`、`l.TRACE()`、`l.DEBUG()`、`l.WARN()`、`l.ERROR()`、`l.FATAL()`。

### 日志级别

除了在构造时通过 `WithLevels` 指定，也可以在运行时用 `Options.Enable` 调整；未被启用的级别，其输出方法会直接返回，不会产生格式化开销。
`IsEnable` 可用于判断某个级别当前是否启用，避免在关闭时仍拼接昂贵参数。

```go
l := logs.New(handlers.NewText(os.Stdout), logs.WithLevels(logs.LevelInfo, logs.LevelError))

l.Options().Enable(logs.LevelInfo, logs.LevelWarn, logs.LevelError) // 只保留这三个级别
if l.ERROR().IsEnable() {
	l.ERROR().Print("输出错误")
}
```

### 结构化字段

字段有三个层次，后一层继承前一层：

1. **全局字段**：通过 `WithAttrs` 或 `Logs.AppendAttrs` / `Logger.AppendAttrs` 设置，之后该对象输出的所有日志都会带上；
2. **派生对象**：通过 `Logs.New` / `Logger.New` 派生出携带公共字段的新对象，适合模块、请求等场景；
3. **单条记录**：通过 `Logger.With` 或 `Record.With` 为某一条日志添加字段。

```go
l := logs.New(
	handlers.NewJSON(os.Stdout),
	logs.WithAttrs(map[string]any{"app": "demo", "env": "prod"}), // 全局字段
	logs.WithLevels(logs.AllLevels()...),
)

// 派生：继承全局字段，并追加 module 字段
info := l.INFO().New(map[string]any{"module": "order"})
info.Print("创建订单")

// 单条：仅为这一条日志追加字段，支持链式调用
l.ERROR().With("order_id", 123).With("reason", "库存不足").Print("下单失败")

// AppendAttrs：为某个 Logger 持久追加字段，影响其后续所有输出
errLog := l.ERROR()
errLog.AppendAttrs(map[string]any{"tag": "payment"})
errLog.String("支付失败")
```

> `Logs.New`、`Logger.New`、`AppendAttrs` 都不是并发安全的，应在初始化阶段或单 goroutine 内完成，构造好之后再并发写日志。

### 输出格式

内置三种 `Handler`，均是 `io.Writer` 作为输出目标：

- `handlers.NewText`：纯文本，默认以 `time.RFC3339` 格式显示时间；
- `handlers.NewJSON`：JSON 格式，便于日志采集系统解析；
- `handlers.NewTerm`：终端彩色输出，如果不是写入到 `os.Stdout` 或 `os.Stderr`，会带上控制字符。

```go
handlers.NewText(os.Stdout, handlers.WithTextTimeLayout(logs.DateMilliLayout))
handlers.NewJSON(os.Stdout, handlers.WithJSONNameLevel("level"))
handlers.NewTerm(os.Stdout, handlers.WithTermErrorColor(colors.Red)) // colors 来自 github.com/issue9/term/v3/colors
```

JSON 和文本输出按原始浮点类型的精度格式化切片元素。JSON 无法将 NaN 和正负无穷大表示为数字。单条记录的字段或浮点切片中含有这些值时，`handlers.NewJSON` 会跳过该记录并通过 `WithErrorHandler` 报告错误。预处理公共字段失败时，该批字段不会写入后续记录。

对应的 `WithXxx` 选项可自定义时间格式（如 `WithTextTimeLayout`、`WithJSONTimeFormat`、`WithTermTimeLayout`）、JSON 字段名、终端各级别颜色等。

### 输出目标

任何 `io.Writer` 都可以作为输出目标，各 `Handler` 内部会自动用 `writers.Lock` 包装，保证并发写入不会交错。`writers` 包额外提供几种常用 writer：

```go
// 按文件大小轮转，文件名形如 app-2026-12-17T10-37-36.log
w, err := writers.NewRotate("app-", ".log", "/var/log/demo", 100*1024*1024)
if err != nil {
	panic(err)
}
l := logs.New(handlers.NewText(w), logs.WithLevels(logs.AllLevels()...))
defer l.Free()

// 邮件 writer，通常配合 Dispatch 只将 ERROR/FATAL 发邮件
mail := writers.NewSMTP("user", "pass", "报警", "smtp.example.com:25", []string{"ops@example.com"})
```

### 组合多个 Handler

`handlers.Merge` 把同一条日志写到多个 `Handler`；
`handlers.Dispatch` 按级别把日志分发到不同 `Handler`（未在 map 中出现的级别不会输出）。

```go
// 同时输出到终端和文件
file, err := os.Create("app.log") // 真实项目记得处理 err
if err != nil {
	panic(err)
}
h := handlers.Merge(
	handlers.NewTerm(os.Stdout),
	handlers.NewJSON(file),
)
l := logs.New(h, logs.WithLevels(logs.AllLevels()...))
l.INFO().Print("同时写两处")

// 普通级别写终端，ERROR 额外发邮件（mail 见上一节）
h2 := handlers.Dispatch(map[logs.Level]logs.Handler{
	logs.LevelInfo:  handlers.NewText(os.Stdout),
	logs.LevelWarn:  handlers.NewText(os.Stdout),
	logs.LevelError: handlers.Merge(handlers.NewText(os.Stdout), handlers.NewText(mail)),
})
```

### 采样

`handlers/sampler` 按策略丢弃日志，可用于降低高频日志的量。采样器需要包裹在其它 `Handler` 的最外层；多个策略是「与」关系，全部通过才会被记录。

```go
import "github.com/issue9/logs/v8/handlers/sampler"

// 约 10% 的日志会被记录
l := logs.New(
	sampler.New(handlers.NewText(os.Stdout), sampler.NewUniformStrategy(0.1)),
	logs.WithLevels(logs.AllLevels()...),
)

// 按级别分配权重：ERROR 被记录的概率约为 INFO 的 10 倍，未设置的级别不记录
h := sampler.New(handlers.NewText(os.Stdout), sampler.NewWeightStrategy(map[logs.Level]int8{
	logs.LevelInfo:  1,
	logs.LevelError: 10,
}))
```

### 系统日志

`handlers/system` 提供了对接各平台系统日志的入口：`system.New` 在 Linux/Unix 上对接 syslog，在 Windows 上对接 event log，在 plan9 与 js/wasm 上也有对应实现。

```go
import "github.com/issue9/logs/v8/handlers/system"

l := logs.New(system.New(), logs.WithLevels(logs.AllLevels()...))
l.INFO().Print("写入系统日志")
```

### 接入标准库 log / slog

`WithStd(true)` 会调用 `slog.SetDefault`，让标准库 `log/slog` 的全局输出走当前 logger；
对标准库 `log`，可以用 `LogLogger()` 把某个级别转换成 `*log.Logger`。

```go
l := logs.New(
	handlers.NewText(os.Stdout),
	logs.WithStd(true),
	logs.WithLevels(logs.AllLevels()...),
)

info := l.INFO().LogLogger()
info.Print("标准库 log 输出")

// 也可以直接把 logs 作为 slog.Handler 使用
slogHandler := l.SLogHandler()
```

> `LogLogger()` 返回的 `*log.Logger` 在写入内容以换行结尾时会去掉最后一个换行符，以避免与 `Handler` 自身追加的换行重复。

### 全局选项

| 选项 | 说明 |
| --- | --- |
| `WithLevels` | 启用的级别，不指定则全部禁用 |
| `WithCreated` | 是否记录日志时间 |
| `WithLocation` | 是否记录调用位置（文件:行号） |
| `WithDetail` | 输出 error 时是否附带调用堆栈，仅对 `Error` 方法有效 |
| `WithAttrs` | 全局固定字段，可多次调用叠加；同名字段会 panic |
| `WithLocale` | 设置本地化，配合 `localeutil.Stringer` 参数使用 |
| `WithStd` | 是否接管标准库 `log/slog` 的全局输出 |
| `WithErrorHandler` | `Handler.Handle` 返回错误时的兜底处理，默认输出到 `os.Stderr` |

### 资源释放

由 `New` 创建的根对象持有 `Handler`，调用 `Free()` 会释放 handler 管理的资源（例如关闭 syslog / event log 连接），此后该对象及其派生的所有 `Logs`、`Logger` 都不可用。
通过 `Logs.New` / `Logger.New` 派生的对象，`Free()` 只是把它们归还对象池，不会影响根对象。

```go
l := logs.New(handlers.NewText(os.Stdout), logs.WithLevels(logs.AllLevels()...))
defer l.Free()

req := l.New(map[string]any{"request_id": "abc"})
defer req.Free()
req.INFO().Print("处理请求")
```

## 安装

```bash
go get github.com/issue9/logs/v8
```

## 版权

本项目采用 [MIT](https://opensource.org/licenses/MIT) 开源授权许可证，完整的授权说明可在 [LICENSE](LICENSE) 文件中找到。

[benchmarks](benchmarks) 源自 <https://github.com/uber-go/zap/tree/master/benchmarks>，有其自己的许可证。
