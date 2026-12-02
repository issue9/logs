// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs_test

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"os"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
)

type (
	marshalObject    string
	marshalErrObject string
)

var _ logs.AttrMarshaler = marshalObject("")

func (o marshalObject) MarshalAttr() string { return string(o) }

func (o marshalObject) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(o))
}

func (o marshalErrObject) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal json error")
}

func TestLogs(t *testing.T) {
	a := assert.New(t, false)
	buf := new(bytes.Buffer)
	l := logs.New(handlers.NewText(buf, ""), logs.WithLocation(true), logs.WithCreated(true))
	a.NotNil(l)
	l.Options().Enable(logs.LevelInfo, logs.LevelWarn, logs.LevelDebug, logs.LevelTrace, logs.LevelError, logs.LevelFatal)

	testLogger := func(a *assert.Assertion, p func(...any), pf func(string, ...any), w *bytes.Buffer) {
		a.TB().Helper()

		p("p1")
		val := w.String()
		a.Contains(val, "p1").
			Contains(val, "logs_test.go:47") // 行数是否正确

		pf("p2")
		val = w.String()
		a.Contains(val, "p2").
			Contains(val, "logs_test.go:52") // 行数是否正确
	}

	testLogger(a, l.INFO().Print, l.INFO().Printf, buf)
	testLogger(a, l.DEBUG().Print, l.DEBUG().Printf, buf)
	testLogger(a, l.TRACE().Print, l.TRACE().Printf, buf)
	testLogger(a, l.WARN().Print, l.WARN().Printf, buf)
	testLogger(a, l.ERROR().Print, l.ERROR().Printf, buf)
	testLogger(a, l.FATAL().Print, l.FATAL().Printf, buf)

	// 根对象无法回收
	l.Free()
	a.NotNil(l.ERROR())
}

func TestLogs_Logger(t *testing.T) {
	a := assert.New(t, false)
	l := logs.New(handlers.NewNop())

	for _, lv := range []logs.Level{-1, logs.LevelFatal + 1} {
		a.PanicString(func() { l.Logger(lv) }, "参数 lv 的值不是一个有效的值")
	}

	a.NotNil(l.Logger(logs.LevelDebug))
}

func TestLogs_New(t *testing.T) {
	a := assert.New(t, false)

	buf := new(bytes.Buffer)
	l := logs.New(handlers.NewText(buf, ""))
	a.NotNil(l)

	l1 := l.New(map[string]any{"a1": 1})
	a.NotNil(l1)

	a.Equal(l1.INFO(), l1.INFO()) // 确保不会每次都构建新对象

	l1.ERROR().String("abc")
	a.Equal(buf.String(), "[ERRO] abc a1=1\n")

	buf.Reset()
	l2 := l1.New(map[string]any{"a2": 2})
	l2.ERROR().String("abc")
	a.Equal(buf.String(), "[ERRO] abc a1=1 a2=2\n")

	l1.Free()
	l1.Free()
}

func TestLogs_AppendAttrs(t *testing.T) {
	a := assert.New(t, false)
	buf := new(bytes.Buffer)
	l := logs.New(handlers.NewText(buf, ""))
	a.NotNil(l)

	l.AppendAttrs(map[string]any{"a1": 1})
	l.INFO().Print("123")
	a.Equal(buf.String(), "[INFO] 123 a1=1\n")

	al := l.New(map[string]any{"b1": 1})
	a.NotNil(al)

	buf.Reset()
	al.TRACE().String("abc")
	a.Equal(buf.String(), "[TRAC] abc a1=1 b1=1\n")

	buf.Reset()
	al.AppendAttrs(map[string]any{"a2": marshalObject("a2")})
	al.TRACE().String("abc")
	a.Equal(buf.String(), "[TRAC] abc a1=1 b1=1 a2=a2\n")
}

func TestOptions_IsEnable(t *testing.T) {
	a := assert.New(t, false)

	l := logs.New(handlers.NewJSON(os.Stdout))
	o := l.Options()
	a.NotNil(l)
	o.Enable(logs.LevelInfo, logs.LevelWarn, logs.LevelDebug, logs.LevelTrace, logs.LevelError, logs.LevelFatal)
	a.True(o.IsEnable(logs.LevelInfo)).
		True(o.IsEnable(logs.LevelFatal)).
		True(o.IsEnable(logs.LevelWarn))

	o.Enable(logs.LevelWarn, logs.LevelError)
	a.False(o.IsEnable(logs.LevelInfo)).
		False(o.IsEnable(logs.LevelFatal)).
		True(o.IsEnable(logs.LevelWarn)).
		True(o.IsEnable(logs.LevelError))

	buf := new(bytes.Buffer)
	l = logs.New(handlers.NewText(buf, ""))
	o = l.Options()
	a.NotNil(l)
	o.Enable(logs.LevelWarn, logs.LevelError)

	a.True(l.WARN().IsEnable())

	a.False(l.FATAL().IsEnable())

	// enable=false
	buf.Reset()
	inst := l.FATAL()
	inst.NewRecord().With("k1", "v1").With("k2", "v2").Error(errors.New("err"))
	a.Zero(buf.Len())

	// 运行过程中调整了 Level 的值
	o.Enable(logs.LevelFatal)
	inst = l.FATAL()
	inst.NewRecord().With("k1", "v1") // k1=v1 并未保存
	inst.NewRecord().With("k2", "v2").Error(errors.New("err"))
	a.NotContains(buf.String(), "k1=v1").
		Contains(buf.String(), "k2=v2").
		Contains(buf.String(), "err")
}

func TestOptions_EnableInvalid(t *testing.T) {
	a := assert.New(t, false)
	l := logs.New(handlers.NewText(new(bytes.Buffer), ""))
	o := l.Options()

	// 非法级别应被忽略，且不会 panic
	o.Enable(logs.Level(-1), logs.Level(8), logs.LevelInfo)
	a.True(o.IsEnable(logs.LevelInfo)).
		False(o.IsEnable(logs.Level(-1))).
		False(o.IsEnable(logs.Level(8))).
		False(o.IsEnable(logs.Level(100)))
}
