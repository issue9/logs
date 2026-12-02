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

	textBuf := new(bytes.Buffer)
	jsonBuf := new(bytes.Buffer)
	w := Merge(NewText(textBuf, ""), NewJSON(jsonBuf))

	l := logs.New(w)
	l.WARN().Printf("warnf test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test"}`+"\n").
		Equal(textBuf.String(), "[WARN] warnf test\n")

	// Handler.New()

	textBuf.Reset()
	jsonBuf.Reset()

	w = w.New(l.Options().Detail(), logs.LevelWarn, []logs.Attr{{K: "a1", V: "v1"}})
	l = logs.New(w)
	l.WARN().Printf("warnf test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test","attrs":[{"a1":"v1"}]}`+"\n").
		Equal(textBuf.String(), "[WARN] warnf test a1=v1\n")

	// Handler.New().New()

	textBuf.Reset()
	jsonBuf.Reset()

	w = w.New(l.Options().Detail(), logs.LevelWarn, []logs.Attr{{K: "a2", V: uint8(3)}})
	l = logs.New(w)
	l.WARN().Printf("warnf test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test","attrs":[{"a1":"v1"},{"a2":3}]}`+"\n").
		Equal(textBuf.String(), "[WARN] warnf test a1=v1 a2=3\n")
}
