// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

package journal

import (
	"encoding/binary"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

func TestBuildMessage(t *testing.T) {
	tests := []struct {
		name        string
		level       logs.Level
		path        string
		line        int
		message     buffer.BufferFunc
		handlerAttr []logs.Attr
		recordAttr  []logs.Attr
		want        []byte
	}{
		{
			name:        "single line",
			level:       logs.LevelInfo,
			path:        "/tmp/app.go",
			line:        12,
			message:     func(buf *buffer.Buffer) { buf.AppendString("ready") },
			handlerAttr: []logs.Attr{{K: "APP_NAME", V: "journal"}},
			recordAttr:  []logs.Attr{{K: "REQUEST_ID", V: 17}},
			want:        []byte("PRIORITY=6\nCODE_FILE=/tmp/app.go\nCODE_LINE=12\nMESSAGE=ready\nAPP_NAME=journal\nREQUEST_ID=17\n"),
		},
		{
			name:  "multi line",
			level: logs.LevelError,
			message: func(buf *buffer.Buffer) {
				buf.AppendString("line 1\nline 2")
			},
			handlerAttr: []logs.Attr{{K: "DETAIL", V: "first\nsecond"}},
			recordAttr:  []logs.Attr{{K: "COUNT", V: 2}},
			want: func() []byte {
				want := []byte("PRIORITY=3\nCODE_FILE=\nCODE_LINE=0\n")
				want = append(want, multilineField("MESSAGE", []byte("line 1\nline 2"))...)
				want = append(want, multilineField("DETAIL", []byte("first\nsecond"))...)
				return append(want, []byte("COUNT=2\n")...)
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, false)
			handler := New().(*journalHandler)
			l := logs.New(handler, logs.WithLocation(true))
			defer l.Free()

			warn := l.WARN()
			record := warn.NewRecord()
			record.Path = tt.path
			record.Line = tt.line
			record.AppendMessage = tt.message
			record.Attrs = tt.recordAttr

			buf := newJournalTestBuffer(t)
			handler.Prepare(l.WARN(), tt.level, tt.handlerAttr)
			handler.buildMessage(buf, warn, record)

			a.Equal(string(buf.Bytes()), string(tt.want))
		})
	}
}

func TestAppendString(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
		want  []byte
	}{
		{
			name:  "不换行",
			key:   "MESSAGE",
			value: "hello",
			want:  []byte("MESSAGE=hello\n"),
		},
		{
			name:  "多行",
			key:   "MESSAGE",
			value: "first\nsecond",
			want:  multilineField("MESSAGE", []byte("first\nsecond")),
		},
		{
			name:  "空",
			key:   "EMPTY",
			value: "",
			want:  []byte("EMPTY=\n"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, false)
			buf := newJournalTestBuffer(t)
			appendString(buf, tt.key, tt.value)
			a.Equal(buf.Bytes(), tt.want)
		})
	}
}

func TestAppendBytes(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value []byte
		want  []byte
	}{
		{
			name:  "单行",
			key:   "DATA",
			value: []byte{0xff, 'x'},
			want:  []byte{'D', 'A', 'T', 'A', '=', 0xff, 'x', '\n'},
		},
		{
			name:  "多行",
			key:   "DATA",
			value: []byte{0xff, '\n', 0x00},
			want:  multilineField("DATA", []byte{0xff, '\n', 0x00}),
		},
		{
			name:  "空",
			key:   "EMPTY",
			value: nil,
			want:  []byte("EMPTY=\n"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, false)
			buf := newJournalTestBuffer(t)
			appendBytes(buf, tt.key, tt.value)
			a.Equal(buf.Bytes(), tt.want)
		})
	}
}

func TestAppendBufferFunc(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []byte
	}{
		{
			name:  "单行",
			value: "hello",
			want:  []byte("MESSAGE=hello\n"),
		},
		{
			name:  "多行",
			value: "line one\nline two",
			want:  multilineField("MESSAGE", []byte("line one\nline two")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, false)
			buf := newJournalTestBuffer(t)
			appendBufferFunc(buf, "MESSAGE", func(tmp *buffer.Buffer) {
				tmp.AppendString(tt.value)
			})
			a.Equal(buf.Bytes(), tt.want)
		})
	}
}

func newJournalTestBuffer(t *testing.T) *buffer.Buffer {
	t.Helper()
	buf := buffer.New(false)
	t.Cleanup(buf.Free)
	return buf
}

func multilineField(key string, value []byte) []byte {
	out := append([]byte(key), '\n')
	var size [8]byte
	binary.LittleEndian.PutUint64(size[:], uint64(len(value)))
	out = append(out, size[:]...)
	out = append(out, value...)
	return append(out, '\n')
}
