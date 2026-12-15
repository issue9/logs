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
BenchmarkDisabledWithoutFields/logs-4   	594994335	         2.818 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledWithoutFields/Zap-4    	322773378	         3.771 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledWithoutFields/rs/zerolog-4         	514937144	         2.264 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledAccumulatedContext/logs-4          	523656818	         2.122 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledAccumulatedContext/Zap-4           	311512911	         4.561 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledAccumulatedContext/rs/zerolog-4    	458435430	         2.487 ns/op	       0 B/op	       0 allocs/op
BenchmarkDisabledAddingFields/logs-4                	 1730593	       613.2 ns/op	     752 B/op	       9 allocs/op
BenchmarkDisabledAddingFields/Zap-4                 	 2953112	       405.8 ns/op
BenchmarkDisabledAddingFields/rs/zerolog-4          	31352678	        36.65 ns/op	      24 B/op	       1 allocs/op
BenchmarkWithoutFields/logs-4                       	 7162164	       193.8 ns/op	      24 B/op	       1 allocs/op
BenchmarkWithoutFields/Zap-4                        	 5200861	       230.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkWithoutFields/rs/zerolog-4                 	 8026132	       156.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkAccumulatedContext/logs-4                  	 6569690	       192.7 ns/op	      24 B/op	       1 allocs/op
BenchmarkAccumulatedContext/Zap-4                   	 5033049	       244.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkAccumulatedContext/rs/zerolog-4            	 7516138	       172.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkAddingFields/logs-4                        	  375586	      3189 ns/op	    1258 B/op	      19 allocs/op
BenchmarkAddingFields/Zap-4                         	  432156	      2436 ns/op	     801 B/op	       5 allocs/op
BenchmarkAddingFields/rs/zerolog-4                  	  495444	      2091 ns/op	     184 B/op	      11 allocs/op

```

```go
import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
)

l := logs.New(handlers.NewTextHandler(...))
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
