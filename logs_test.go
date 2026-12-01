// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"github.com/issue9/assert/v6"
)

func TestLogs(t *testing.T) {
	a := assert.New(t, false)
	buf := new(bytes.Buffer)
	l := New(NewTextHandler(buf), WithLocation(true), WithCreated(MicroLayout))
	a.NotNil(l)
	l.Options().Enable(LevelInfo, LevelWarn, LevelDebug, LevelTrace, LevelError, LevelFatal)

	testLogger := func(a *assert.Assertion, p func(...any), pf func(string, ...any), w *bytes.Buffer) {
		a.TB().Helper()

		p("p1")
		val := w.String()
		a.Contains(val, "p1").
			Contains(val, "logs_test.go:26") // 行数是否正确

		pf("p2")
		val = w.String()
		a.Contains(val, "p2").
			Contains(val, "logs_test.go:31") // 行数是否正确
	}

	testLogger(a, l.INFO().Print, l.INFO().Printf, buf)
	testLogger(a, l.DEBUG().Print, l.DEBUG().Printf, buf)
	testLogger(a, l.TRACE().Print, l.TRACE().Printf, buf)
	testLogger(a, l.WARN().Print, l.WARN().Printf, buf)
	testLogger(a, l.ERROR().Print, l.ERROR().Printf, buf)
	testLogger(a, l.FATAL().Print, l.FATAL().Printf, buf)

	// 根对象无法回收
	l.Free()
	a.StrictEqual(l.freeState, freeStateRoot)
}

func TestLogs_Logger(t *testing.T) {
	a := assert.New(t, false)
	l := New(NewNopHandler())

	for _, lv := range []Level{-1, LevelFatal + 1} {
		a.PanicString(func() { l.Logger(lv) }, "参数 lv 的值不是一个有效的值")
	}

	a.NotNil(l.Logger(LevelDebug))
}

func TestLogs_New(t *testing.T) {
	a := assert.New(t, false)

	buf := new(bytes.Buffer)
	l := New(NewTextHandler(buf))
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
	l := New(NewTextHandler(buf))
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

	l := New(NewJSONHandler(os.Stdout))
	o := l.Options()
	a.NotNil(l)
	o.Enable(LevelInfo, LevelWarn, LevelDebug, LevelTrace, LevelError, LevelFatal)
	a.True(o.IsEnable(LevelInfo)).
		True(o.IsEnable(LevelFatal)).
		True(o.IsEnable(LevelWarn))

	o.Enable(LevelWarn, LevelError)
	a.False(o.IsEnable(LevelInfo)).
		False(o.IsEnable(LevelFatal)).
		True(o.IsEnable(LevelWarn)).
		True(o.IsEnable(LevelError))

	buf := new(bytes.Buffer)
	l = New(NewTextHandler(buf))
	o = l.Options()
	a.NotNil(l)
	o.Enable(LevelWarn, LevelError)

	a.True(l.WARN().IsEnable())

	a.False(l.FATAL().IsEnable())

	// enable=false
	buf.Reset()
	inst := l.FATAL()
	inst.NewRecord().With("k1", "v1").With("k2", "v2").Error(errors.New("err"))
	a.Zero(buf.Len())

	// 运行过程中调整了 Level 的值
	o.Enable(LevelFatal)
	inst = l.FATAL()
	inst.NewRecord().With("k1", "v1") // k1=v1 并未保存
	inst.NewRecord().With("k2", "v2").Error(errors.New("err"))
	a.NotContains(buf.String(), "k1=v1").
		Contains(buf.String(), "k2=v2").
		Contains(buf.String(), "err")
}

func TestOptions_EnableInvalid(t *testing.T) {
	a := assert.New(t, false)
	l := New(NewTextHandler(new(bytes.Buffer)))
	o := l.Options()

	// 非法级别应被忽略，且不会 panic
	o.Enable(Level(-1), Level(8), LevelInfo)
	a.True(o.IsEnable(LevelInfo)).
		False(o.IsEnable(Level(-1))).
		False(o.IsEnable(Level(8))).
		False(o.IsEnable(Level(100)))
}
