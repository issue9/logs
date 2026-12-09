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
}
