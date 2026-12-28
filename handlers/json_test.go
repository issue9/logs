// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"github.com/issue9/source"

	"github.com/issue9/logs/v8"
)

func TestJSONHandler(t *testing.T) {
	a := assert.New(t, false)
	layout := time.RFC3339
	now := time.Now()
	path := source.CurrentFile()

	buf := new(bytes.Buffer)
	l := logs.New(
		NewJSON(buf, WithJSONNameLevel("l"), WithJSONNameMessage("ms\"g"), WithJSONTimeFormat(layout)),
		logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...),
	)
	warn := l.WARN()
	warn.AppendAttrs(map[string]any{"k1": "v1", "k2": "v2"})
	e := l.WARN().NewRecord()
	e.With("m1", marshalObject(`m"1`)).String("msg")
	a.Equal(buf.String(), `{"l":"WARN","ms\"g":"msg","created":"`+now.Format(layout)+`","path":"`+path+`:36","attrs":[{"k1":"v1"},{"k2":"v2"},{"m1":"m\"1"}]}`+"\n")

	b1 := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	l = logs.New(
		NewJSON(io.MultiWriter(b1, b2)),
		logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...),
	)
	warn = l.WARN()
	e = warn.NewRecord()
	e.With("m1", marshalObject("m1")).String("msg")
	a.Equal(b1.String(), `{"level":"WARN","message":"msg","created":"`+now.Format(layout)+`","path":"`+path+`:47","attrs":[{"m1":"m1"}]}`+"\n").
		Equal(b1.String(), b2.String())

	// error

	buf.Reset()
	errBuf := &bytes.Buffer{}
	l = logs.New(
		NewJSON(buf),
		logs.WithLocation(true),
		logs.WithLevels(logs.AllLevels()...),
		logs.WithErrorHandler(func(err any) { fmt.Fprint(errBuf, err) }),
	)
	e = l.WARN().NewRecord()
	e.With("m1", marshalObject("m1")).With("m2", marshalErrObject("m2")).String("msg")
	a.Empty(buf.Bytes()).NotEmpty(errBuf.Bytes())

	// error 类型的属性输出其 Error()

	buf.Reset()
	l = logs.New(NewJSON(buf), logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...))
	e = l.WARN().NewRecord()
	e.With("e1", errors.New("boom")).String("msg")
	a.Contains(buf.String(), `"e1":"boom"`)
}

func TestJSONAppendValueAddedTypes(t *testing.T) {
	now := time.Date(2026, time.December, 16, 8, 20, 30, 0, time.UTC)
	duration := 1500 * time.Millisecond

	tests := []struct {
		name string
		val  any
		want string
	}{
		{name: "bool", val: true, want: "true"},
		{name: "duration", val: duration, want: `"1.5s"`},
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
		{name: "float32 slice", val: []float32{0.1, 1.25, -2.5}, want: `[0.1,1.25,-2.5]`},
		{name: "float64 slice", val: []float64{1.0000000000000002, 1.25, -2.5}, want: `[1.0000000000000002,1.25,-2.5]`},
		{name: "string slice", val: []string{`a"b`, "c"}, want: `["a\"b","c"]`},
		{name: "time slice", val: []time.Time{now}, want: `["2026-12-16"]`},
		{name: "duration slice", val: []time.Duration{duration}, want: `["1.5s"]`},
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

func TestJSONNonFiniteFloats(t *testing.T) {
	for _, tt := range []struct {
		name string
		val  any
	}{
		{"float64 NaN", math.NaN()},
		{"float32 NaN", float32(math.NaN())},
		{"float64 +Inf", math.Inf(1)},
		{"float32 -Inf", float32(math.Inf(-1))},
		{"float32 slice", []float32{1, float32(math.NaN())}},
		{"float64 slice", []float64{1, math.Inf(-1)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, false)
			buf, errBuf := new(bytes.Buffer), new(bytes.Buffer)
			l := logs.New(NewJSON(buf), logs.WithLevels(logs.LevelInfo),
				logs.WithErrorHandler(func(err any) { fmt.Fprint(errBuf, err) }))
			l.INFO().With("number", tt.val).String("msg")
			a.Empty(buf.Bytes()).NotEmpty(errBuf.Bytes())
		})
	}
}

func TestJSONPrepareInvalidFloat(t *testing.T) {
	a := assert.New(t, false)
	buf, errBuf := new(bytes.Buffer), new(bytes.Buffer)
	h := NewJSON(buf)
	dest, err := h.Prepare([]byte("prefix"), []logs.Attr{{K: "n", V: math.Inf(1)}})
	a.Error(err).Equal(string(dest), "prefix")

	l := logs.New(h, logs.WithLevels(logs.LevelInfo),
		logs.WithAttrs(map[string]any{"n": math.NaN()}),
		logs.WithErrorHandler(func(err any) { fmt.Fprint(errBuf, err) }))
	l.INFO().With("n", []float32{0.1, 0.2}).String("msg")
	a.NotEmpty(errBuf.Bytes()).Equal(buf.String(), "{\"level\":\"INFO\",\"message\":\"msg\",\"attrs\":[{\"n\":[0.1,0.2]}]}\n")
}
