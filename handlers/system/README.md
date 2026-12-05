# system

提供了适配各个操作系统的系统日志的 logs.Handler 实现

## wasm/js

简单地将日志通过浏览器的 console.info/error 等方法输出。如果需要测试，要将 Go 的 wasm 执行包装器添加到 PATH 中，linux 和 unix 可以使用以下命令：

```bash
PATH="$(go env GOROOT)/lib/wasm:$PATH" GOOS=js GOARCH=wasm go test -cover ./
```

## unix

使用的是 syslog 日志系统，不支持 macOS 12 及以上版本的系统。

## linux

优先使用 journal 的日志系统，如果不支持 journal 日志则会回退到 syslog 日志系统。

## windows

使用 eventlog 记录日志。

## macOS

暂时不支持苹果系统的系统日志。
