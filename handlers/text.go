// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"io"
	"slices"
	"time"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/writers"
)

// TextAppender 自定义文本序列化需要实现的接口
type TextAppender = internal.TextAppender

type textHandler struct {
	w          io.Writer                   // 由 writers.Lock 包装，保证并发写入不交错；派生对象共享同一个 w。
	timeLayout string                      // 时间显示格式
	levels     [logs.LevelFatal + 1][]byte // 预处理的 level 内容
}

type TextOption func(*textHandler)

// WithTextTimeLayout 自定义时间的显示格式
func WithTextTimeLayout(layout string) TextOption {
	return func(h *textHandler) { h.timeLayout = layout }
}

// NewText 构建将日志以文本格式写入 w 的 [logs.Handler] 实现
func NewText(w io.Writer, o ...TextOption) logs.Handler {
	h := &textHandler{
		w:          writers.Lock(w),
		timeLayout: time.RFC3339,
	}

	for _, opt := range o {
		opt(h)
	}

	buf := buffer.New(false)
	defer buf.Free()
	h.levels = [logs.LevelFatal + 1][]byte{}
	for i := range logs.LevelFatal + 1 {
		h.levels[i] = slices.Clone(buf.AppendBytes('[').AppendString(i.String()).AppendBytes(']').Bytes())
		buf.Reset(false)
	}

	return h
}

func (h *textHandler) Handle(e *logs.Record, attrs []byte, _ []logs.Attr) error {
	return h.handle(e, attrs)
}

// 同时用于 textHandler 和 termHandler，两种显示的时间格式可能不同。
func (h *textHandler) handle(e *logs.Record, attrs []byte) error {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()

	buf.AppendBytes(h.levels[e.Level()]...)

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

	buf.AppendBytes(attrs...)

	buf.Modify(func(b []byte) []byte { return internal.AppendAttrsAsText(b, e.Attrs, h.timeLayout) })

	buf.AppendBytes('\n')

	// 必须要在 Buffer 回收之前将内容写入 h.w。一次性写入，性能更好一些。
	_, err := h.w.Write(buf.Bytes())
	return err
}

func (h *textHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	return internal.AppendAttrsAsText(dest, attrs, h.timeLayout), nil
}
