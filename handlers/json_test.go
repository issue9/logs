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
	layout := time.RFC3339
	now := time.Now()

	buf := new(bytes.Buffer)
	l := logs.New(NewJSON(buf, WithJSONNameLevel("l"), WithJSONNameMessage("ms\"g"), WithJSONTimeFormat(layout)), logs.WithCreated(true), logs.WithLocation(true))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject(`m"1`))
	l.Handler().Handle(e, nil, nil)
	a.Equal(buf.String(), `{"l":"WARN","ms\"g":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m\"1"}]}`+"\n")

	b1 := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	l = logs.New(NewJSON(io.MultiWriter(b1, b2)), logs.WithCreated(true), logs.WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	l.Handler().Handle(e, nil, nil)
	a.Equal(b1.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m1"}]}`+"\n").
		Equal(b1.String(), b2.String())

	// error

	buf.Reset()
	l = logs.New(NewJSON(buf), logs.WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1")).With("m2", marshalErrObject("m2"))
	l.Handler().Handle(e, nil, nil)
	// 引入 json/v2 之后，错误信息会随机显示不同的？
	a.True(strings.HasPrefix(buf.String(), `{"level":"WARN","message":"msg","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m1"},{"m2":"Err(json:`))

	// error 类型的属性输出其 Error()

	buf.Reset()
	l = logs.New(NewJSON(buf), logs.WithCreated(true), logs.WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("e1", errors.New("boom"))
	l.Handler().Handle(e, nil, nil)
	a.Contains(buf.String(), `"e1":"boom"`).NotContains(buf.String(), "Err(")
}
