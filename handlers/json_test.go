// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
)

func TestJSONHandler(t *testing.T) {
	a := assert.New(t, false)
	layout := logs.MilliLayout
	now := time.Now()

	buf := new(bytes.Buffer)
	l := logs.New(NewJSON(buf), logs.WithCreated(layout), logs.WithLocation(true))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject(`m"1`))
	l.WARN().Handler().Handle(e)
	a.Equal(buf.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m\"1"}]}`+"\n")

	b1 := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	l = logs.New(NewJSON(io.MultiWriter(b1, b2)), logs.WithCreated(layout), logs.WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	l.WARN().Handler().Handle(e)
	a.Equal(b1.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m1"}]}`+"\n").
		Equal(b1.String(), b2.String())

	// error

	buf.Reset()
	l = logs.New(NewJSON(buf), logs.WithCreated(layout), logs.WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1")).With("m2", marshalErrObject("m2"))
	l.WARN().Handler().Handle(e)
	// 引入 json/v2 之后，错误信息会随机显示不同的？
	a.True(strings.HasPrefix(buf.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m1"},{"m2":"Err(json:`))

	// error 类型的属性输出其 Error()

	buf.Reset()
	l = logs.New(NewJSON(buf), logs.WithCreated(layout), logs.WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("e1", errors.New("boom"))
	l.WARN().Handler().Handle(e)
	a.Contains(buf.String(), `"e1":"boom"`).NotContains(buf.String(), "Err(")

	// Handler.New

	buf.Reset()
	h := NewJSON(buf)
	l = logs.New(h, logs.WithLocation(true), logs.WithDetail(true))
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h = h.New(l.Options().Detail(), logs.LevelWarn, []logs.Attr{{K: "attr1", V: 3.5}})
	h.Handle(e)
	a.Equal(buf.String(), `{"level":"WARN","message":"msg","path":"path.go:20","attrs":[{"attr1":3.5},{"k1":"v1"},{"k2":"v2"}]}`+"\n")

	// Handler.New().New()
	buf.Reset()
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h.New(l.Options().Detail(), logs.LevelWarn, []logs.Attr{{K: "a1", V: int8(5)}, {K: "a2", V: uint(8)}}).Handle(e)
	a.Equal(buf.String(), `{"level":"WARN","message":"msg","path":"path.go:20","attrs":[{"attr1":3.5},{"a1":5},{"a2":8},{"k1":"v1"},{"k2":"v2"}]}`+"\n")
}
