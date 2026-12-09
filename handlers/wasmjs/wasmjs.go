// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build js && wasm

// Package wasmjs 提供适配浏览器端的 [logs.Handler]
//
// 可使用以下代码进行测试：
//
//	PATH="$(go env GOROOT)/lib/wasm:$PATH" GOOS=js GOARCH=wasm go test -cover ./
package wasmjs

import (
	"fmt"
	"strconv"
	"syscall/js"
	"time"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

type jsHandler struct {
	funcName map[*logs.Logger]string
	attrs    map[*logs.Logger][]logs.Attr
}

// New 声明用于浏览器端的 [logs.Handler] 实现
//
// 仅是简单地将日志转换到浏览器的 console 实例中。
func New() logs.Handler {
	return &jsHandler{
		funcName: make(map[*logs.Logger]string, 10),
		attrs:    make(map[*logs.Logger][]logs.Attr, 10),
	}
}

func (h *jsHandler) Prepare(l *logs.Logger, lv logs.Level, attrs []logs.Attr) {
	h.funcName[l] = getFuncNameByLevel(lv)
	h.attrs[l] = attrs
}

func (h *jsHandler) ReleasePrepare(l *logs.Logger) {
	delete(h.attrs, l)
	delete(h.funcName, l)
}

func getFuncNameByLevel(lv logs.Level) string {
	switch lv {
	case logs.LevelDebug:
		return "debug"
	case logs.LevelError:
		return "error"
	case logs.LevelFatal:
		return "error"
	case logs.LevelInfo:
		return "info"
	case logs.LevelTrace:
		return "debug"
	case logs.LevelWarn:
		return "warn"
	default:
		return "info"
	}
}

func (h *jsHandler) Handle(e *logs.Record, l *logs.Logger) error {
	println("------------------", h.funcName[l], len(h.funcName))
	return h.handle(e, l, h.funcName[l])
}

// call 为 console.info 等方法的名称，比如 info 和 error 等
func (h *jsHandler) handle(e *logs.Record, l *logs.Logger, call string) error {
	var vals = make([]any, 0, 4)

	if e.Options().Created() {
		vals = append(vals, js.Global().Get("Date").New(e.Created.UnixMilli()))
	}

	if e.Options().Location() {
		vals = append(vals, e.Path+":"+strconv.Itoa(e.Line))
	}

	b := buffer.New(e.Options().Detail())
	e.AppendMessage(b)
	vals = append(vals, string(b.Bytes()))
	b.Free()

	attrs := js.Global().Get("Map").New()
	appendAttrs(attrs, h.attrs[l])
	appendAttrs(attrs, e.Attrs)
	vals = append(vals, attrs)

	console := js.Global().Get("console")
	console.Call(call, vals...)

	return nil
}

// 将 attrs 追加到 js 的 Map 中
//
// m 是 js 的 Map 类型
func appendAttrs(m js.Value, attrs []logs.Attr) {
	for _, attr := range attrs {
		m.Call("set", attr.K, jsValue(attr.V))
	}
}

func jsValue(v any) any {
	switch val := v.(type) {
	case nil, bool, string,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64,
		js.Value, []any, map[string]any:
		return val
	case error:
		return val.Error()
	case time.Time:
		return val.Format(time.RFC3339)
	case *time.Time:
		return (*val).Format(time.RFC3339)
	default:
		return fmt.Sprint(val)
	}
}
