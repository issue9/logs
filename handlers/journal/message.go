// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

package journal

import (
	"bytes"
	"encoding/binary"
	"strconv"
	"strings"
	"time"

	"github.com/issue9/conv"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

func (h *journalHandler) buildMessage(buf *buffer.Buffer, l *logs.Logger, e *logs.Record) {
	appendString(buf, "PRIORITY", strconv.Itoa(h.priority[l]))

	if e.Options().Location() {
		appendString(buf, "CODE_FILE", e.Path)
		appendString(buf, "CODE_LINE", strconv.Itoa(e.Line))
	}
	if e.Options().Created() {
		appendString(buf, "CREATED", e.Created.Format(time.RFC3339))
	}

	appendBufferFunc(buf, "MESSAGE", e.AppendMessage)

	for _, attr := range h.attrs[l] {
		appendString(buf, strings.ToUpper(attr.K), conv.MustString(attr.V, ""))
	}
	for _, attr := range e.Attrs {
		appendString(buf, strings.ToUpper(attr.K), conv.MustString(attr.V, ""))
	}
}

// 要求 K 必须是大写的
func appendString(buf *buffer.Buffer, k, v string) {
	if strings.ContainsRune(v, '\n') {
		buf.AppendString(k).
			AppendBytes('\n').
			Modify(func(b []byte) []byte {
				return binary.LittleEndian.AppendUint64(b, uint64(len(v)))
			}).
			AppendString(v).
			AppendBytes('\n')
	} else {
		buf.AppendString(k).AppendBytes('=').AppendString(v).AppendBytes('\n')
	}
}

func appendBytes(buf *buffer.Buffer, k string, v []byte) {
	if bytes.IndexByte(v, '\n') >= 0 {
		buf.AppendString(k).
			AppendBytes('\n').
			Modify(func(b []byte) []byte {
				return binary.LittleEndian.AppendUint64(b, uint64(len(v)))
			}).
			AppendBytes(v...).
			AppendBytes('\n')
	} else {
		buf.AppendString(k).AppendBytes('=').AppendBytes(v...).AppendBytes('\n')
	}
}

func appendBufferFunc(buf *buffer.Buffer, k string, f buffer.BufferFunc) {
	tmp := buffer.New(buf.Detail())
	tmp.AppendFunc(f)
	bs := tmp.Bytes()
	appendBytes(buf, k, bs)
	tmp.Free()
}
