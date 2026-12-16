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
	"github.com/issue9/source"

	"github.com/issue9/logs/v8"
)

func TestTextHandler(t *testing.T) {
	a := assert.New(t, false)
	layout := logs.DateMilliLayout
	now := time.Now()
	path := source.CurrentFile()

	buf := new(bytes.Buffer)
	l := logs.New(
		NewText(buf, WithTextTimeLayout(layout)),
		logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...),
	)
	warn := l.WARN()
	warn.AppendAttrs(map[string]any{"k1": "v1", "k2": "v2"})
	e := warn.NewRecord()
	e.With("m1", marshalObject("m1")).String("msg")
	a.Equal(buf.String(), "[WARN] "+now.Format(layout)+" "+path+":33\tmsg k1=v1 k2=v2 m1=m1\n")

	b1 := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	b3 := new(bytes.Buffer)
	l = logs.New(
		NewText(io.MultiWriter(b1, b2, b3), WithTextTimeLayout(layout)),
		logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...),
	)
	warn = l.WARN()
	warn.AppendAttrs(map[string]any{"k1": "v1", "k2": "v2"})
	e = warn.NewRecord()
	e.With("m1", marshalObject("m1")).String("msg")
	a.Equal(b1.String(), "[WARN] "+now.Format(layout)+" "+path+":46\tmsg k1=v1 k2=v2 m1=m1\n")
	a.Equal(b2.String(), "[WARN] "+now.Format(layout)+" "+path+":46\tmsg k1=v1 k2=v2 m1=m1\n")
	a.Equal(b3.String(), "[WARN] "+now.Format(layout)+" "+path+":46\tmsg k1=v1 k2=v2 m1=m1\n")
}
