// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"encoding/json/jsontext"
	"errors"
	"time"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

type (
	marshalObject    string
	marshalErrObject string
)

var (
	_ logs.TextAppender = marshalObject("")
	_ JSONAppender      = marshalObject("")
)

func (o marshalObject) AppendText(dest []byte, _ func([]byte, any) []byte) []byte {
	return append(dest, string(o)...)
}

func (o marshalObject) AppendJSON(dest []byte, _ func([]byte, any) []byte) []byte {
	dest, _ = jsontext.AppendQuote(dest, string(o))
	return dest
}

func (o marshalErrObject) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal json error")
}

func initRecord(e *logs.Record, now time.Time) {
	e.AppendMessage = func(b *buffer.Buffer) { b.AppendString("msg") }
	e.Path = "path.go"
	e.Line = 20
	if !now.IsZero() {
		e.Created = now
	}
	e.Attrs = []logs.Attr{
		{K: "k1", V: "v1"},
		{K: "k2", V: "v2"},
	}
}
