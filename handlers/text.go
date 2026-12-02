// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"io"
	"slices"
	"sync"
	"time"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/writers"
)

var textPool = &sync.Pool{New: func() any { return &textHandler{} }}

type textHandler struct {
	w io.Writer // 由 writers.Lock 包装，保证并发写入不交错；派生对象共享同一个 w。

	timeLayout string // 时间显示格式
	attrs      []byte // 预编译的属性值
	level      []byte // 预处理的 level 内容
	detail     bool
	isFree     bool
}

// NewText 返回将 [logs.Record] 以普通文本的形式写入 w 的对象
func NewText(w io.Writer, timeLayout string) logs.Handler {
	if timeLayout == "" {
		timeLayout = time.RFC3339
	}

	h := textPool.Get().(*textHandler)
	h.w = writers.Lock(w)
	h.timeLayout = timeLayout
	h.attrs = h.attrs[:0]
	h.level = h.level[:0]
	h.detail = false
	h.isFree = false
	return h
}

func (h *textHandler) Handle(e *logs.Record) error { return h.handle(e) }

func (h *textHandler) Free() {
	if !h.isFree {
		h.isFree = true
		textPool.Put(h)
	}
}

// 同时用于 texthandler 和 termHandler，两种显示的时间格式可能不同。
func (h *textHandler) handle(e *logs.Record) error {
	buf := buffer.New(h.detail)
	defer buf.Free()

	buf.AppendBytes(h.level...)

	var indent byte = ' '
	if e.Options().Created() {
		buf.AppendBytes(' ').AppendTime(e.Created, h.timeLayout)
		indent = '\t'
	}

	if e.Options().Location() {
		buf.AppendBytes(' ').AppendString(e.Path).AppendBytes(':').AppendInt(int64(e.Line), 10)
		indent = '\t'
	}

	buf.AppendBytes(indent).AppendFunc(e.AppendMessage)

	buf.AppendBytes(h.attrs...)

	h.buildAttrs(buf, e.Attrs)

	buf.AppendBytes('\n')

	// 必须要在 Buffer 回收之前将内容写入 h.w。一次性写入，性能更好一些。
	_, err := h.w.Write(buf.Bytes())
	return err
}

func (h *textHandler) New(detail bool, lv logs.Level, attrs []logs.Attr) logs.Handler {
	buf := buffer.New(false)
	defer buf.Free()

	buf.AppendBytes(h.attrs...)
	h.buildAttrs(buf, attrs)

	hh := textPool.Get().(*textHandler)
	hh.w = h.w
	hh.timeLayout = h.timeLayout
	hh.attrs = slices.Clone(buf.Bytes())
	buf.Reset(false)
	hh.level = slices.Clone(buf.AppendBytes('[').AppendString(lv.String()).AppendBytes(']').Bytes())
	hh.detail = detail
	hh.isFree = false
	return hh
}

func (h *textHandler) buildAttrs(b *buffer.Buffer, attrs []logs.Attr) {
	for _, p := range attrs {
		b.AppendBytes(' ').AppendString(p.K).AppendBytes('=')
		switch v := p.V.(type) {
		case string:
			b.AppendString(v)
		case int:
			b.AppendInt(int64(v), 10)
		case int64:
			b.AppendInt(v, 10)
		case int32:
			b.AppendInt(int64(v), 10)
		case int16:
			b.AppendInt(int64(v), 10)
		case int8:
			b.AppendInt(int64(v), 10)
		case uint:
			b.AppendUint(uint64(v), 10)
		case uint64:
			b.AppendUint(v, 10)
		case uint32:
			b.AppendUint(uint64(v), 10)
		case uint16:
			b.AppendUint(uint64(v), 10)
		case uint8:
			b.AppendUint(uint64(v), 10)
		case float32:
			b.AppendFloat(float64(v), 'f', -1, 32)
		case float64:
			b.AppendFloat(v, 'f', -1, 64)
		default:
			b.Append(p.V)
		}
	}
}
