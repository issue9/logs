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
	want := "prefix string=value int=-1 int64=-2 int32=-3 int16=-4 int8=-5 uint=1 uint64=2 uint32=3 uint16=4 uint8=5 float32=1.25 float64=-2.5 time=" + timeF + " other=[1 2]"
	a.Equal(string(b), want)

	// 插入空对象，结果不变
	AppendAttrsAsText(b, nil, timeLayout)
	a.Equal(string(b), want)
}
