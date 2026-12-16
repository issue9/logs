logs
[![Go](https://github.com/issue9/logs/actions/workflows/go.yml/badge.svg)](https://github.com/issue9/logs/actions/workflows/go.yml)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/issue9/logs/v8)](https://pkg.go.dev/github.com/issue9/logs/v8)
![Go version](https://img.shields.io/github/go-mod/go-version/issue9/logs)
[![codecov](https://codecov.io/gh/issue9/logs/branch/master/graph/badge.svg)](https://codecov.io/gh/issue9/logs)
======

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

```go
import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
)

l := logs.New(handlers.NewText(...), logs.WithLevels(logs.AllLevels()...))
l.DEBUG().Print("debug start...")

l.ERROR().AppendAttrs(map[string]interface{}{"k1":"v1"})
l.ERROR().Printf("带默认参数 k1=v1") // 不用 With 指定 k1，err 全都自动带上此参数
```

安装
---

```bash
go get github.com/issue9/logs/v8
```

版权
---

本项目采用 [MIT](https://opensource.org/licenses/MIT) 开源授权许可证，完整的授权说明可在 [LICENSE](LICENSE) 文件中找到。

[benchmarks](benchmarks) 源自 <https://github.com/uber-go/zap/tree/master/benchmarks>，有其自己的许可证。
