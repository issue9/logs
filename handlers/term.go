// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"io"
	"sync"

	"github.com/issue9/term/v3/colors"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/writers"
)

type termHandler struct {
	textHandler
	levels *[logs.LevelFatal + 1][]byte // 将所有的颜色进行缓存
}

var termPool = &sync.Pool{New: func() any { return &termHandler{} }}

var defaultTermColors = map[logs.Level]colors.Color{
	logs.LevelInfo:  colors.Green,
	logs.LevelDebug: colors.Yellow,
	logs.LevelTrace: colors.Yellow,
	logs.LevelWarn:  colors.Yellow,
	logs.LevelError: colors.Red,
	logs.LevelFatal: colors.Red,
}

// NewTerm 构建将日志写入终端的 [logs.Handler] 实现
//
// w 表示终端的接口，可以是 [os.Stderr] 或是 [os.Stdout]，如果是其它则会带控制字符一起输出；
// foreColors 表示各类别信息的字符颜色，背景始终是默认色。如果为 nil，会使用一个默认的值；
func NewTerm(w io.Writer, foreColors map[logs.Level]colors.Color, timeLayout string) logs.Handler {
	if w == nil {
		panic("参数 w 不能为空")
	}

	if timeLayout == "" {
		timeLayout = logs.MilliLayout
	}

	levels := &[logs.LevelFatal + 1][]byte{}
	for l, cc := range defaultTermColors {
		if c, found := foreColors[l]; found {
			cc = c
		} else {
			cc = colors.Default
		}
		levels[l] = []byte("[" + colors.Sprint(colors.Normal, cc, colors.Default, l.String()) + "]")
	}

	h := termPool.Get().(*termHandler)
	h.w = writers.Lock(w)
	h.timeLayout = timeLayout
	h.levels = levels
	h.attrs = h.attrs[:0]
	h.level = nil
	h.isFree = false
	return h
}

func (h *termHandler) Free() {
	if !h.isFree {
		h.isFree = true
		termPool.Put(h)
	}
}

func (h *termHandler) Handle(e *logs.Record) error { return h.handle(e) }

func (h *termHandler) New(lv logs.Level, attrs []logs.Attr) logs.Handler {
	if !logs.IsValidLevel(lv) {
		panic("无效的参数 lv")
	}

	b := buffer.New(false)
	defer b.Free()
	internal.AppendAttrsAsText(b, attrs)

	hh := termPool.Get().(*termHandler)
	hh.w = h.w
	hh.timeLayout = h.timeLayout
	hh.attrs = append(hh.attrs[:0], h.attrs...)
	hh.attrs = append(hh.attrs, b.Bytes()...)
	hh.level = (*h.levels)[lv]
	hh.levels = h.levels
	hh.isFree = false
	return hh
}
