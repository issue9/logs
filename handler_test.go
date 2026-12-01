// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"github.com/issue9/term/v3/colors"

	"github.com/issue9/logs/v8/buffer"
)

type (
	marshalObject    string
	marshalErrObject string
)

var _ AttrMarshaler = marshalObject("")

func (o marshalObject) MarshalAttr() string { return string(o) }

func (o marshalObject) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(o))
}

func (o marshalErrObject) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal json error")
}

func initRecord(e *Record, now time.Time) {
	e.AppendMessage = func(b *buffer.Buffer) { b.AppendString("msg") }
	e.AppendLocation = func(b *buffer.Buffer) { b.AppendString("path.go:20") }
	if !now.IsZero() {
		e.AppendCreated = func(b *buffer.Buffer) { b.AppendTime(now, e.logger.options.createdFormat) }
	}
	e.Attrs = []Attr{
		{K: "k1", V: "v1"},
		{K: "k2", V: "v2"},
	}
}

func TestTextHandler(t *testing.T) {
	a := assert.New(t, false)

	layout := MilliLayout
	now := time.Now()

	buf := new(bytes.Buffer)
	l := New(NewTextHandler(buf), WithCreated(layout), WithLocation(true))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	e.output()
	a.Equal(buf.String(), "[WARN] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")

	b1 := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	b3 := new(bytes.Buffer)
	l = New(NewTextHandler(io.MultiWriter(b1, b2, b3)), WithCreated(layout), WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	e.output()
	a.Equal(b1.String(), "[WARN] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")
	a.Equal(b2.String(), "[WARN] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")
	a.Equal(b3.String(), "[WARN] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")

	// Handler.New

	buf.Reset()
	h := NewTextHandler(buf)
	l = New(h, WithLocation(true), WithDetail(true))
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h = h.New(l.Options().Detail(), LevelWarn, []Attr{{K: "attr1", V: 3.51}})
	h.Handle(e)
	a.Equal(buf.String(), "[WARN] path.go:20\tmsg attr1=3.51 k1=v1 k2=v2\n")

	// Handler.New().New()
	buf.Reset()
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h.New(l.Options().Detail(), LevelWarn, []Attr{{K: "a1", V: int8(5)}, {K: "a2", V: uint(8)}}).Handle(e)
	a.Equal(buf.String(), "[WARN] path.go:20\tmsg attr1=3.51 a1=5 a2=8 k1=v1 k2=v2\n")
}

func TestJSONFormat(t *testing.T) {
	a := assert.New(t, false)
	layout := MilliLayout
	now := time.Now()

	buf := new(bytes.Buffer)
	l := New(NewJSONHandler(buf), WithCreated(layout), WithLocation(true))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject(`m"1`))
	e.output()
	a.Equal(buf.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m\"1"}]}`+"\n")

	b1 := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	l = New(NewJSONHandler(io.MultiWriter(b1, b2)), WithCreated(layout), WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	e.output()
	a.Equal(b1.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m1"}]}`+"\n").
		Equal(b1.String(), b2.String())

	// error

	buf.Reset()
	l = New(NewJSONHandler(buf), WithCreated(layout), WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1")).With("m2", marshalErrObject("m2"))
	e.output()
	// 引入 json/v2 之后，错误信息会随机显示不同的？
	a.True(strings.HasPrefix(buf.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m1"},{"m2":"Err(json:`))

	// error 类型的属性输出其 Error()

	buf.Reset()
	l = New(NewJSONHandler(buf), WithCreated(layout), WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("e1", errors.New("boom"))
	e.output()
	a.Contains(buf.String(), `"e1":"boom"`).NotContains(buf.String(), "Err(")

	// Handler.New

	buf.Reset()
	h := NewJSONHandler(buf)
	l = New(h, WithLocation(true), WithDetail(true))
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h = h.New(l.Options().Detail(), LevelWarn, []Attr{{K: "attr1", V: 3.5}})
	h.Handle(e)
	a.Equal(buf.String(), `{"level":"WARN","message":"msg","path":"path.go:20","attrs":[{"attr1":3.5},{"k1":"v1"},{"k2":"v2"}]}`+"\n")

	// Handler.New().New()
	buf.Reset()
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h.New(l.Options().Detail(), LevelWarn, []Attr{{K: "a1", V: int8(5)}, {K: "a2", V: uint(8)}}).Handle(e)
	a.Equal(buf.String(), `{"level":"WARN","message":"msg","path":"path.go:20","attrs":[{"attr1":3.5},{"a1":5},{"a2":8},{"k1":"v1"},{"k2":"v2"}]}`+"\n")
}

func TestTermHandler(t *testing.T) {
	a := assert.New(t, false)

	a.PanicString(func() { NewTermHandler(nil, nil) }, "参数 w 不能为空")

	layout := MilliLayout
	now := time.Now()

	buf := new(bytes.Buffer)
	l := New(NewTermHandler(buf, nil), WithCreated(layout), WithLocation(true))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	e.output()
	a.Equal(buf.String(), "[\033[33;49mWARN\033[0m] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")

	// Handler.New

	buf.Reset()
	h := NewTermHandler(buf, nil)
	l = New(h, WithLocation(true), WithDetail(true))
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h = h.New(l.Options().Detail(), LevelWarn, []Attr{{K: "attr1", V: 3.51}})
	h.Handle(e)
	a.Equal(buf.String(), "[\033[33;49mWARN\033[0m] path.go:20\tmsg attr1=3.51 k1=v1 k2=v2\n")

	// Handler.New().New()
	buf.Reset()
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h.New(l.Options().Detail(), LevelWarn, []Attr{{K: "a1", V: int8(5)}, {K: "a2", V: uint(8)}}).Handle(e)
	a.Equal(buf.String(), "[\033[33;49mWARN\033[0m] path.go:20\tmsg attr1=3.51 a1=5 a2=8 k1=v1 k2=v2\n")

	buf.Reset()
	l = New(NewTermHandler(buf, map[Level]colors.Color{LevelInfo: colors.Blue}))
	l.INFO().String("custom color")
	a.Equal(buf.String(), "[\033[34;49mINFO\033[0m] custom color\n")
}

func TestDispatchHandler(t *testing.T) {
	a := assert.New(t, false)

	textBuf := new(bytes.Buffer)
	jsonBuf := new(bytes.Buffer)

	a.PanicString(func() {
		NewDispatchHandler(map[Level]Handler{
			LevelInfo: NewTextHandler(textBuf),
			LevelWarn: NewJSONHandler(jsonBuf),
		})
	}, "需指定所有 Level 对应的对象")

	w := NewDispatchHandler(map[Level]Handler{
		LevelInfo:  NewTextHandler(textBuf),
		LevelWarn:  NewJSONHandler(jsonBuf),
		LevelDebug: NewTextHandler(textBuf),
		LevelError: NewTextHandler(textBuf),
		LevelFatal: NewTextHandler(textBuf),
		LevelTrace: NewTextHandler(textBuf),
	})

	l := New(w)
	l.WARN().Printf("warnf test")
	l.INFO().Print("info test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test"}`+"\n").
		Equal(textBuf.String(), "[INFO] info test\n")
}

func TestMergeHandler(t *testing.T) {
	a := assert.New(t, false)

	textBuf := new(bytes.Buffer)
	jsonBuf := new(bytes.Buffer)
	w := MergeHandler(NewTextHandler(textBuf), NewJSONHandler(jsonBuf))

	l := New(w)
	l.WARN().Printf("warnf test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test"}`+"\n").
		Equal(textBuf.String(), "[WARN] warnf test\n")

	// Handler.New()

	textBuf.Reset()
	jsonBuf.Reset()

	w = w.New(l.Options().Detail(), LevelWarn, []Attr{{K: "a1", V: "v1"}})
	l = New(w)
	l.WARN().Printf("warnf test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test","attrs":[{"a1":"v1"}]}`+"\n").
		Equal(textBuf.String(), "[WARN] warnf test a1=v1\n")

	// Handler.New().New()

	textBuf.Reset()
	jsonBuf.Reset()

	w = w.New(l.Options().Detail(), LevelWarn, []Attr{{K: "a2", V: uint8(3)}})
	l = New(w)
	l.WARN().Printf("warnf test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test","attrs":[{"a1":"v1"},{"a2":3}]}`+"\n").
		Equal(textBuf.String(), "[WARN] warnf test a1=v1 a2=3\n")
}
