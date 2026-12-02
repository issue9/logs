// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
)

func TestTextHandler(t *testing.T) {
	a := assert.New(t, false)
	layout := logs.DateMilliLayout
	now := time.Now()

	buf := new(bytes.Buffer)
	l := logs.New(NewText(buf, layout), logs.WithCreated(true), logs.WithLocation(true))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	l.WARN().Handler().Handle(e)
	a.Equal(buf.String(), "[WARN] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")

	b1 := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	b3 := new(bytes.Buffer)
	l = logs.New(NewText(io.MultiWriter(b1, b2, b3), layout), logs.WithCreated(true), logs.WithLocation(true))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	l.WARN().Handler().Handle(e)
	a.Equal(b1.String(), "[WARN] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")
	a.Equal(b2.String(), "[WARN] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")
	a.Equal(b3.String(), "[WARN] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")

	// Handler.New

	buf.Reset()
	h := NewText(buf, layout)
	l = logs.New(h, logs.WithLocation(true), logs.WithDetail(true))
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h = h.New(l.Options().Detail(), logs.LevelWarn, []logs.Attr{{K: "attr1", V: 3.51}})
	h.Handle(e)
	a.Equal(buf.String(), "[WARN] path.go:20\tmsg attr1=3.51 k1=v1 k2=v2\n")

	// Handler.New().New()
	buf.Reset()
	e = l.WARN().NewRecord()
	initRecord(e, time.Time{})
	h.New(l.Options().Detail(), logs.LevelWarn, []logs.Attr{{K: "a1", V: int8(5)}, {K: "a2", V: uint(8)}}).Handle(e)
	a.Equal(buf.String(), "[WARN] path.go:20\tmsg attr1=3.51 a1=5 a2=8 k1=v1 k2=v2\n")
}
