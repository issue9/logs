// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
)

func TestMerge(t *testing.T) {
	a := assert.New(t, false)

	textBuf1 := new(bytes.Buffer)
	jsonBuf1 := new(bytes.Buffer)
	w1 := Merge(NewText(textBuf1), NewJSON(jsonBuf1))

	t.Run("单层", func(t *testing.T) {
		a = a.New(t)
		l := logs.New(w1, logs.WithLevels(logs.AllLevels()...)).New(map[string]any{"k1": 1})
		l.WARN().Printf("warnf test")

		a.Equal(jsonBuf1.String(), `{"level":"WARN","message":"warnf test","attrs":[{"k1":1}]}`+"\n").
			Equal(textBuf1.String(), "[WARN] warnf test k1=1\n")
	})

	t.Run("嵌套多层", func(t *testing.T) {
		a = a.New(t)

		textBuf1.Reset()
		jsonBuf1.Reset()
		textBuf2 := new(bytes.Buffer)
		jsonBuf2 := new(bytes.Buffer)
		w2 := Merge(NewText(textBuf2), NewJSON(jsonBuf2))

		w := Merge(w1, w2)
		l := logs.New(w, logs.WithLevels(logs.AllLevels()...)).New(map[string]any{"k2": 2})
		l.WARN().Printf("warnf test")

		a.Equal(jsonBuf1.String(), `{"level":"WARN","message":"warnf test","attrs":[{"k2":2}]}`+"\n").
			Equal(textBuf1.String(), "[WARN] warnf test k2=2\n")
		a.Equal(jsonBuf2.String(), `{"level":"WARN","message":"warnf test","attrs":[{"k2":2}]}`+"\n").
			Equal(textBuf2.String(), "[WARN] warnf test k2=2\n")
	})
}

func TestDispatchHandler(t *testing.T) {
	a := assert.New(t, false)

	textBuf := new(bytes.Buffer)
	jsonBuf := new(bytes.Buffer)

	a.PanicString(func() {
		Dispatch(map[logs.Level]logs.Handler{
			logs.LevelInfo: NewText(textBuf),
			logs.LevelWarn: NewJSON(jsonBuf),
		})
	}, "需指定所有 Level 对应的对象")

	w := Dispatch(map[logs.Level]logs.Handler{
		logs.LevelInfo:  NewText(textBuf),
		logs.LevelWarn:  NewJSON(jsonBuf),
		logs.LevelDebug: NewText(textBuf),
		logs.LevelError: NewText(textBuf),
		logs.LevelFatal: NewText(textBuf),
		logs.LevelTrace: NewText(textBuf),
	})

	l := logs.New(w, logs.WithLevels(logs.AllLevels()...))
	l.WARN().Printf("warnf test")
	l.INFO().Print("info test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test"}`+"\n").
		Equal(textBuf.String(), "[INFO] info test\n")
}

// 不同的 Logs 属性长度不同，其 Prepare 结果也会不同。
// 共享同一个 Merge 时，不能使用其它 Logs 的 Prepare 偏移。
func TestMerge_DifferentAttrLengths(t *testing.T) {
	a := assert.New(t, false)
	textBuf := new(bytes.Buffer)
	jsonBuf := new(bytes.Buffer)
	w := Merge(NewText(textBuf), NewJSON(jsonBuf))
	l := logs.New(w, logs.WithLevels(logs.AllLevels()...))

	short := l.New(map[string]any{"k": 1})
	long := l.New(map[string]any{"k": "a-very-long-value-xxxxxxxx"})

	// long 的 Prepare 会覆盖 w 内部的偏移，short 的输出不能受影响。
	short.WARN().String("short")
	a.Equal(textBuf.String(), "[WARN] short k=1\n").
		Equal(jsonBuf.String(), `{"level":"WARN","message":"short","attrs":[{"k":1}]}`+"\n")

	textBuf.Reset()
	jsonBuf.Reset()

	long.INFO().String("long")
	a.Equal(textBuf.String(), "[INFO] long k=a-very-long-value-xxxxxxxx\n").
		Equal(jsonBuf.String(), `{"level":"INFO","message":"long","attrs":[{"k":"a-very-long-value-xxxxxxxx"}]}`+"\n")
}

// 不同的 Logs 属性长度不同，其 Prepare 结果也会不同。
// 共享同一个 Dispatch 时，不能使用其它 Logs 的 Prepare 偏移。
func TestDispatch_DifferentAttrLengths(t *testing.T) {
	a := assert.New(t, false)
	infoBuf := new(bytes.Buffer)
	warnBuf := new(bytes.Buffer)
	w := Dispatch(map[logs.Level]logs.Handler{
		logs.LevelInfo:  NewText(infoBuf),
		logs.LevelTrace: NewText(new(bytes.Buffer)),
		logs.LevelDebug: NewText(new(bytes.Buffer)),
		logs.LevelWarn:  NewText(warnBuf),
		logs.LevelError: NewText(new(bytes.Buffer)),
		logs.LevelFatal: NewText(new(bytes.Buffer)),
	})
	l := logs.New(w, logs.WithLevels(logs.AllLevels()...))

	short := l.New(map[string]any{"k": 1})
	long := l.New(map[string]any{"k": "a-very-long-value-xxxxxxxx"})

	// long 的 Prepare 会覆盖 w 内部的偏移，short 的输出不能受影响。
	short.INFO().String("short")
	long.WARN().String("long")
	a.Equal(infoBuf.String(), "[INFO] short k=1\n").
		Equal(warnBuf.String(), "[WARN] long k=a-very-long-value-xxxxxxxx\n")
}
