// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package internal

import (
	"testing"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
)

func TestAppendAttrsAsText(t *testing.T) {
	a := assert.New(t, false)
	b := []byte("prefix")

	now := time.Now()
	timeLayout := logs.DateNanoLayout

	b = AppendAttrsAsText(b, []logs.Attr{
		{K: "string", V: "value"},
		{K: "int", V: int(-1)},
		{K: "int64", V: int64(-2)},
		{K: "int32", V: int32(-3)},
		{K: "int16", V: int16(-4)},
		{K: "int8", V: int8(-5)},
		{K: "uint", V: uint(1)},
		{K: "uint64", V: uint64(2)},
		{K: "uint32", V: uint32(3)},
		{K: "uint16", V: uint16(4)},
		{K: "uint8", V: uint8(5)},
		{K: "float32", V: float32(1.25)},
		{K: "float64", V: float64(-2.5)},
		{K: "time", V: now},
		{K: "other", V: []int{1, 2}},
	}, timeLayout)

	timeF := now.Format(timeLayout)
	want := "prefix string=value int=-1 int64=-2 int32=-3 int16=-4 int8=-5 uint=1 uint64=2 uint32=3 uint16=4 uint8=5 float32=1.25 float64=-2.5 time=" + timeF + " other=[1,2]"
	a.Equal(string(b), want)

	// 插入空对象，结果不变
	AppendAttrsAsText(b, nil, timeLayout)
	a.Equal(string(b), want)
}

func TestAppendTextAddedTypes(t *testing.T) {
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
		{name: "duration", val: duration, want: "1.5s"},
		{name: "duration pointer", val: durationPtr, want: "1.5s"},
		{name: "bool slice", val: []bool{true, false}, want: "[true,false]"},
		{name: "int slice", val: []int{-1, 2}, want: "[-1,2]"},
		{name: "int8 slice", val: []int8{-1, 2}, want: "[-1,2]"},
		{name: "int16 slice", val: []int16{-1, 2}, want: "[-1,2]"},
		{name: "int32 slice", val: []int32{-1, 2}, want: "[-1,2]"},
		{name: "int64 slice", val: []int64{-1, 2}, want: "[-1,2]"},
		{name: "uint slice", val: []uint{1, 2}, want: "[1,2]"},
		{name: "uint8 slice", val: []uint8{1, 2}, want: "[1,2]"},
		{name: "uint16 slice", val: []uint16{1, 2}, want: "[1,2]"},
		{name: "uint32 slice", val: []uint32{1, 2}, want: "[1,2]"},
		{name: "uint64 slice", val: []uint64{1, 2}, want: "[1,2]"},
		{name: "float32 slice", val: []float32{1.25, -2.5}, want: "[1.25,-2.5]"},
		{name: "float64 slice", val: []float64{1.25, -2.5}, want: "[1.25,-2.5]"},
		{name: "string slice", val: []string{"a", "b"}, want: "[a,b]"},
		{name: "time slice", val: []time.Time{now}, want: `["2026-12-16"]`},
		{name: "time pointer slice", val: []*time.Time{timePtr}, want: `["2026-12-16"]`},
		{name: "duration slice", val: []time.Duration{duration}, want: `["1.5s"]`},
		{name: "duration pointer slice", val: []*time.Duration{durationPtr}, want: `["1.5s"]`},
		{name: "empty int slice", val: []int{}, want: "[]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, false)
			got := appendText([]byte("prefix:"), tt.val, "2006-01-02")
			a.Equal(string(got), "prefix:"+tt.want)
		})
	}
}
