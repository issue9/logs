// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"github.com/issue9/term/v3/colors"

	"github.com/issue9/logs/v8"
)

func TestTermHandler(t *testing.T) {
	a := assert.New(t, false)
	layout := time.TimeOnly
	now := time.Now()

	a.PanicString(func() { NewTerm(nil, nil, layout) }, "参数 w 不能为空")

	buf := new(bytes.Buffer)
	l := logs.New(NewTerm(buf, nil, layout), logs.WithCreated(true), logs.WithLocation(true))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	l.WARN().Handler().Handle(e)
	a.Equal(buf.String(), "[\033[33;49mWARN\033[0m] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")

	// Handler.New

	buf.Reset()
	h := NewTerm(buf, nil, layout)
	l = logs.New(h, logs.WithLocation(true), logs.WithDetail(true))
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h = h.New(l.Options().Detail(), logs.LevelWarn, []logs.Attr{{K: "attr1", V: 3.51}})
	h.Handle(e)
	a.Equal(buf.String(), "[\033[33;49mWARN\033[0m] path.go:20\tmsg attr1=3.51 k1=v1 k2=v2\n")

	// Handler.New().New()
	buf.Reset()
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h.New(l.Options().Detail(), logs.LevelWarn, []logs.Attr{{K: "a1", V: int8(5)}, {K: "a2", V: uint(8)}}).Handle(e)
	a.Equal(buf.String(), "[\033[33;49mWARN\033[0m] path.go:20\tmsg attr1=3.51 a1=5 a2=8 k1=v1 k2=v2\n")

	buf.Reset()
	l = logs.New(NewTerm(buf, map[logs.Level]colors.Color{logs.LevelInfo: colors.Blue}, layout))
	l.INFO().String("custom color")
	a.Equal(buf.String(), "[\033[34;49mINFO\033[0m] custom color\n")
}
