// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"io"

	"github.com/issue9/term/v3/colors"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/writers"
)

type termHandler struct {
	textHandler
	colors [logs.LevelFatal + 1]colors.Color
}

type TermOption func(*termHandler)

// WithTermTimeLayout 自定义时间的显示格式
func WithTermTimeLayout(layout string) TermOption {
	return func(h *termHandler) { h.timeLayout = layout }
}

// WithTermColor 指定终端 lv 级别日志的颜色
func WithTermColor(lv logs.Level, c colors.Color) TermOption {
	return func(h *termHandler) { h.colors[lv] = c }
}

// NewTerm 构建将日志写入终端的 [logs.Handler] 实现
//
// w 表示终端的接口，可以是 [os.Stderr] 或是 [os.Stdout]，如果是其它则会带控制字符一起输出；
// foreColors 表示各类别信息的字符颜色，背景始终是默认色。如果为 nil，会使用一个默认的值；
func NewTerm(w io.Writer, o ...TermOption) logs.Handler {
	h := &termHandler{
		w:          writers.Lock(w),
		timeLayout: logs.MilliLayout,
		colors: [logs.LevelFatal + 1]colors.Color{
			logs.LevelInfo:  colors.Green,
			logs.LevelDebug: colors.Yellow,
			logs.LevelTrace: colors.Yellow,
			logs.LevelWarn:  colors.Yellow,
			logs.LevelError: colors.Red,
			logs.LevelFatal: colors.Red,
		},
	}

	for _, opt := range o {
		opt(h)
	}

	for l := range logs.LevelFatal + 1 {
		h.levels[l] = []byte("[" + colors.Sprint(colors.Normal, h.colors[l], colors.Default, l.String()) + "]")
	}

	return h
}

func (h *termHandler) Handle(e *logs.Record, attrs []byte, _ []logs.Attr) error {
	return h.handle(e, attrs)
}

func (h *termHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	return internal.AppendAttrsAsText(dest, attrs, h.timeLayout), nil
}
