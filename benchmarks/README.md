# benchmarks

与主流日志库的性能对比。代码源自 <https://github.com/uber-go/zap/tree/master/benchmarks>。

执行 Go 的测试脚本即可以获取比较结果：

```bash
go test -bench=.
```

或是用正则过滤，只比较相关的库：

```bash
go test -bench='/logs|/Zap$'
```
