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

func (h *journalHandler) buildMessage(buf *buffer.Buffer, e *logs.Record, attrs []byte) {
	buf.Modify(func(dest []byte) []byte {
		dest = append(dest, h.priorities[e.Level()]...)

		if e.Options().Location() {
			dest = appendString(dest, "CODE_FILE", e.Path)
			dest = appendString(dest, "CODE_LINE", strconv.Itoa(e.Line))
		}
		if e.Options().Created() {
			dest = appendString(dest, "CREATED", e.Created.Format(time.RFC3339))
		}

		dest = appendBufferFunc(dest, "MESSAGE", e.AppendMessage)

		dest = append(dest, attrs...)

		for _, attr := range e.Attrs {
			dest = appendString(dest, strings.ToUpper(attr.K), conv.MustString(attr.V, ""))
		}

		return dest
	})
}

func (h *journalHandler) buildAttrs(dest []byte, attrs []logs.Attr) []byte {
	for _, attr := range attrs {
		dest = appendString(dest, strings.ToUpper(attr.K), conv.MustString(attr.V, ""))
	}
	return dest
}

// 要求 K 必须是大写的
func appendString(dest []byte, k, v string) []byte {
	if strings.ContainsRune(v, '\n') {
		dest = append(dest, k...)
		dest = append(dest, '\n')
		dest = binary.LittleEndian.AppendUint64(dest, uint64(len(v)))
		dest = append(dest, v...)
		dest = append(dest, '\n')
	} else {
		dest = append(dest, k...)
		dest = append(dest, '=')
		dest = append(dest, v...)
		dest = append(dest, '\n')
	}

	return dest
}

func appendBytes(bs []byte, k string, v []byte) []byte {
	if bytes.IndexByte(v, '\n') >= 0 {
		bs = append(bs, k...)
		bs = append(bs, '\n')
		bs = binary.LittleEndian.AppendUint64(bs, uint64(len(v)))
		bs = append(bs, v...)
		bs = append(bs, '\n')
	} else {
		bs = append(bs, k...)
		bs = append(bs, '=')
		bs = append(bs, v...)
		bs = append(bs, '\n')
	}
	return bs
}

func appendBufferFunc(bs []byte, k string, f buffer.BufferFunc) []byte {
	tmp := buffer.New(false)
	tmp.AppendFunc(f)
	bs = appendBytes(bs, k, tmp.Bytes())
	tmp.Free()
	return bs
}
