// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

package syslog

import (
	"fmt"
	"strings"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

func TestFindAttr(t *testing.T) {
	attrs1 := []logs.Attr{
		{K: "id", V: "handler"},
		{K: "number", V: 42},
		{K: "nil", V: "hidden"},
		{K: "nil", V: nil},
	}

	attrs2 := []logs.Attr{
		{K: "id", V: "record"},
	}

	tests := []struct {
		name string
		want string
	}{
		{name: "", want: ""},
		{name: "missing", want: ""},
		{name: "id", want: "record"},
		{name: "number", want: "42"},
		{name: "nil", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.New(t, true).Equal(findAttr(attrs1, attrs2, tt.name), tt.want)
		})
	}
}

func TestAppendSD(t *testing.T) {
	tests := []struct {
		name   string
		sdid   string
		attrs1 []byte
		attrs2 []logs.Attr
		want   string
	}{
		{name: "nil value", sdid: "test@32473", want: "-"},
		{
			name:   "attributes",
			sdid:   "test@32473",
			attrs1: []byte(` key="value" count="2"`),
			attrs2: []logs.Attr{{K: "k1", V: "v2"}},
			want:   `[test@32473 key="value" count="2" k1="v2"]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := buffer.New(false)
			defer buf.Free()

			appendSD(buf, tt.sdid, tt.attrs1, tt.attrs2)

			assert.New(t, true).Equal(string(buf.Bytes()), tt.want)
		})
	}
}

func TestAppendSDKV(t *testing.T) {
	dest := appendSDKV(nil, logs.Attr{K: "key", V: `a"b]c\d`})
	assert.New(t, true).Equal(string(dest), ` key="a\"b\]c\\d"`)
}

func TestAppendField(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "nil value", input: "", want: "-"},
		{name: "value", input: "hostname", want: "hostname"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := buffer.New(false)
			defer buf.Free()

			appendField(buf, tt.input)

			assert.New(t, true).Equal(string(buf.Bytes()), tt.want)
		})
	}
}

func TestPrependOctetCount(t *testing.T) {
	a := assert.New(t, true)

	// 覆盖 MSG-LEN 位数变化时的前缀和消息内容。
	for _, msgLen := range []int{0, 1, 9, 10, 99, 100, 1000} {
		buf := buffer.New(false)
		buf.AppendString(strings.Repeat("x", msgLen))
		prependOctetCount(buf)

		msg := strings.Repeat("x", msgLen)
		a.Equal(string(buf.Bytes()), fmt.Sprintf("%d %s", msgLen, msg))
		buf.Free()
	}
}
