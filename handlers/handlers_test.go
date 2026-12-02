// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

const layout = logs.MilliLayout

type (
	marshalObject    string
	marshalErrObject string
)

var _ logs.AttrMarshaler = marshalObject("")

func (o marshalObject) MarshalAttr() string { return string(o) }

func (o marshalObject) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(o))
}

func (o marshalErrObject) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal json error")
}

func initRecord(e *logs.Record, now time.Time) {
	e.AppendMessage = func(b *buffer.Buffer) { b.AppendString("msg") }
	e.AppendLocation = func(b *buffer.Buffer) { b.AppendString("path.go:20") }
	if !now.IsZero() {
		e.AppendCreated = func(b *buffer.Buffer) { b.AppendTime(now, layout) }
	}
	e.Attrs = []logs.Attr{
		{K: "k1", V: "v1"},
		{K: "k2", V: "v2"},
	}
}
