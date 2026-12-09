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

type textHandler struct {
	w          io.Writer               // 由 writers.Lock 包装，保证并发写入不交错；派生对象共享同一个 w。
	timeLayout string                  // 时间显示格式
	attrs      map[*logs.Logger][]byte // 预编译的属性值
	level      map[*logs.Logger][]byte // 预处理的 level 内容
}

// NewText 构建将日志以文本格式写入 w 的 [logs.Handler] 实现
func NewText(w io.Writer, timeLayout string) logs.Handler {
	if timeLayout == "" {
		timeLayout = time.RFC3339
	}

	return &textHandler{
		w:          writers.Lock(w),
		timeLayout: timeLayout,
		attrs:      map[*logs.Logger][]byte{},
		level:      map[*logs.Logger][]byte{},
	}
}

func (h *textHandler) Handle(e *logs.Record, l *logs.Logger) error { return h.handle(e, l) }

// 同时用于 textHandler 和 termHandler，两种显示的时间格式可能不同。
func (h *textHandler) handle(e *logs.Record, l *logs.Logger) error {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()

	buf.AppendBytes(h.level[l]...)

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

	buf.AppendBytes(h.attrs[l]...)

	internal.AppendAttrsAsText(buf, e.Attrs)

	buf.AppendBytes('\n')

	// 必须要在 Buffer 回收之前将内容写入 h.w。一次性写入，性能更好一些。
	_, err := h.w.Write(buf.Bytes())
	return err
}

func (h *textHandler) Prepare(l *logs.Logger, lv logs.Level, attrs []logs.Attr) {
	buf := buffer.New(false)
	defer buf.Free()

	internal.AppendAttrsAsText(buf, attrs)
	h.attrs[l] = slices.Clone(buf.Bytes())

	buf.Reset(false)
	h.level[l] = slices.Clone(buf.AppendBytes('[').AppendString(lv.String()).AppendBytes(']').Bytes())
}

func (h *textHandler) ReleasePrepare(l *logs.Logger) {
	delete(h.attrs, l)
	delete(h.level, l)
}
