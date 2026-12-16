// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"errors"
	"io"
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
	l := logs.New(NewJSON(buf, WithJSONNameLevel("l"), WithJSONNameMessage("ms\"g"), WithJSONTimeFormat(layout)), logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject(`m"1`))
	a.NotError(l.Handler().Handle(e, nil, nil)).
		Equal(buf.String(), `{"l":"WARN","ms\"g":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m\"1"}]}`+"\n")

	b1 := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	l = logs.New(NewJSON(io.MultiWriter(b1, b2)), logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	a.NotError(l.Handler().Handle(e, nil, nil)).
		Equal(b1.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"path.go:20","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m1"}]}`+"\n").
		Equal(b1.String(), b2.String())

	// error

	buf.Reset()
	l = logs.New(NewJSON(buf), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1")).With("m2", marshalErrObject("m2"))
	a.Error(l.Handler().Handle(e, nil, nil)).Empty(buf.Bytes())

	// error 类型的属性输出其 Error()

	buf.Reset()
	l = logs.New(NewJSON(buf), logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...))
	e = l.WARN().NewRecord()
	initRecord(e, now)
	e.With("e1", errors.New("boom"))
	a.NotError(l.Handler().Handle(e, nil, nil)).
		Contains(buf.String(), `"e1":"boom"`).
		NotContains(buf.String(), "Err(")
}

func TestJSONAppendValueAddedTypes(t *testing.T) {
	now := time.Date(2026, time.December, 16, 8, 20, 30, 0, time.UTC)
	timePtr := &now
	duration := 1500 * time.Millisecond
	durationPtr := &duration

	tests := []struct {
		name string
		val  any
		want string
	}{
		{name: "bool", val: true, want: "true"},
		{name: "duration", val: duration, want: `"1.5s"`},
		{name: "duration pointer", val: durationPtr, want: `"1.5s"`},
		{name: "bool slice", val: []bool{true, false}, want: `[true,false]`},
		{name: "int slice", val: []int{-1, 2}, want: `[-1,2]`},
		{name: "int8 slice", val: []int8{-1, 2}, want: `[-1,2]`},
		{name: "int16 slice", val: []int16{-1, 2}, want: `[-1,2]`},
		{name: "int32 slice", val: []int32{-1, 2}, want: `[-1,2]`},
		{name: "int64 slice", val: []int64{-1, 2}, want: `[-1,2]`},
		{name: "uint slice", val: []uint{1, 2}, want: `[1,2]`},
		{name: "uint8 slice", val: []uint8{1, 2}, want: `[1,2]`},
		{name: "uint16 slice", val: []uint16{1, 2}, want: `[1,2]`},
		{name: "uint32 slice", val: []uint32{1, 2}, want: `[1,2]`},
		{name: "uint64 slice", val: []uint64{1, 2}, want: `[1,2]`},
		{name: "float32 slice", val: []float32{1.25, -2.5}, want: `[1.25,-2.5]`},
		{name: "float64 slice", val: []float64{1.25, -2.5}, want: `[1.25,-2.5]`},
		{name: "string slice", val: []string{`a"b`, "c"}, want: `["a\"b","c"]`},
		{name: "time slice", val: []time.Time{now}, want: `["2026-12-16"]`},
		{name: "time pointer slice", val: []*time.Time{timePtr}, want: `["2026-12-16"]`},
		{name: "duration slice", val: []time.Duration{duration}, want: `["1.5s"]`},
		{name: "duration pointer slice", val: []*time.Duration{durationPtr}, want: `["1.5s"]`},
		{name: "empty int slice", val: []int{}, want: `[]`},
	}

	h := &jsonHandler{timeLayout: "2006-01-02"}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, false)
			got, err := h.appendValue([]byte("prefix:"), tt.val)
			a.NotError(err).Equal(string(got), "prefix:"+tt.want)
		})
	}
}
