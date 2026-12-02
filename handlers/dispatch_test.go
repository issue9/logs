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

func TestDispatchHandler(t *testing.T) {
	a := assert.New(t, false)

	textBuf := new(bytes.Buffer)
	jsonBuf := new(bytes.Buffer)

	a.PanicString(func() {
		Dispatch(map[logs.Level]logs.Handler{
			logs.LevelInfo: NewText(textBuf, ""),
			logs.LevelWarn: NewJSON(jsonBuf),
		})
	}, "需指定所有 Level 对应的对象")

	w := Dispatch(map[logs.Level]logs.Handler{
		logs.LevelInfo:  NewText(textBuf, ""),
		logs.LevelWarn:  NewJSON(jsonBuf),
		logs.LevelDebug: NewText(textBuf, ""),
		logs.LevelError: NewText(textBuf, ""),
		logs.LevelFatal: NewText(textBuf, ""),
		logs.LevelTrace: NewText(textBuf, ""),
	})

	l := logs.New(w)
	l.WARN().Printf("warnf test")
	l.INFO().Print("info test")

	a.Equal(jsonBuf.String(), `{"level":"WARN","message":"warnf test"}`+"\n").
		Equal(textBuf.String(), "[INFO] info test\n")
}
