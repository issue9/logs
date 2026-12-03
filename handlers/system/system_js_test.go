// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build js && wasm

package system

import (
	"errors"
	"syscall/js"
	"testing"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
)

// consoleCapture 替换 console 的各个输出方法，用于捕获调用。
type consoleCapture struct {
	method  string
	called  bool
	args    []js.Value
	restore []func()
}

func captureConsole(t *testing.T) *consoleCapture {
	t.Helper()

	cc := &consoleCapture{}
	console := js.Global().Get("console")
	for _, method := range []string{"debug", "info", "warn", "error", "log"} {
		old := console.Get(method)
		fn := js.FuncOf(func(this js.Value, args []js.Value) any {
			cc.method = method
			cc.called = true
			cc.args = append([]js.Value(nil), args...)
			return nil
		})
		console.Set(method, fn)
		cc.restore = append(cc.restore, func() {
			console.Set(method, old)
			fn.Release()
		})
	}
	return cc
}

func (cc *consoleCapture) reset() {
	cc.method = ""
	cc.called = false
	cc.args = nil
}

func (cc *consoleCapture) restoreAll() {
	for _, f := range cc.restore {
		f()
	}
}

func TestHandle_Levels(t *testing.T) {
	cc := captureConsole(t)
	defer cc.restoreAll()

	l := logs.New(New())
	tests := []struct {
		name   string
		method string
		log    func()
	}{
		{"Info", "info", func() { l.INFO().String("msg") }},
		{"Debug", "debug", func() { l.DEBUG().String("msg") }},
		{"Trace", "debug", func() { l.TRACE().String("msg") }},
		{"Warn", "warn", func() { l.WARN().String("msg") }},
		{"Error", "error", func() { l.ERROR().String("msg") }},
		{"Fatal", "error", func() { l.FATAL().String("msg") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, true)

			cc.reset()
			tt.log()

			a.True(cc.called, "console 方法未被调用")
			a.Equal(cc.method, tt.method)
			a.Length(cc.args, 2) // message + attrs(Map)
			a.Equal(cc.args[0].String(), "msg")
			a.True(cc.args[1].InstanceOf(js.Global().Get("Map")))
		})
	}
}

func TestHandle_Args(t *testing.T) {
	a := assert.New(t, true)

	cc := captureConsole(t)
	defer cc.restoreAll()

	l := logs.New(New(),
		logs.WithCreated(true),
		logs.WithLocation(true),
		logs.WithAttrs(map[string]any{"root": "r"}),
	)
	child := l.New(map[string]any{"child": 2})
	child.WARN().NewRecord().With("ok", true).String("hello")

	a.True(cc.called)
	a.Equal(cc.method, "warn")
	a.Length(cc.args, 4) // date + path + message + attrs(Map)

	a.True(cc.args[0].InstanceOf(js.Global().Get("Date")))
	a.Contains(cc.args[1].String(), "system_js_test.go:")
	a.Equal(cc.args[2].String(), "hello")

	m := cc.args[3]
	a.True(m.InstanceOf(js.Global().Get("Map")))

	root := m.Call("get", "root")
	a.Equal(root.Type(), js.TypeString)
	a.Equal(root.String(), "r")

	childAttr := m.Call("get", "child")
	a.Equal(childAttr.Type(), js.TypeNumber)
	a.Equal(childAttr.Float(), float64(2))

	ok := m.Call("get", "ok")
	a.Equal(ok.Type(), js.TypeBoolean)
	a.True(ok.Bool())
}

func TestNew_MergeAttrs(t *testing.T) {
	a := assert.New(t, true)

	h := New().(*jsHandler)
	h2 := h.New(logs.LevelInfo, []logs.Attr{{K: "a", V: 1}}).(*jsHandler)
	h3 := h2.New(logs.LevelWarn, []logs.Attr{{K: "b", V: 2}}).(*jsHandler)

	a.Equal(h3.level, logs.LevelWarn)
	a.Length(h3.attrs, 2)
	a.Equal(h3.attrs[0].K, "a")
	a.Equal(h3.attrs[1].K, "b")
}

func TestJSValue(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name string
		in   any
		want any
	}{
		{"nil", nil, nil},
		{"string", "s", "s"},
		{"int", 1, 1},
		{"bool", true, true},
		{"error", errors.New("boom"), "boom"},
		{"struct", struct{ X int }{1}, "{1}"},
		{"time", now, now.Format(time.RFC3339)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, true)
			a.Equal(jsValue(tt.in), tt.want)
		})
	}
}
