// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"io"
	"slices"

	"github.com/issue9/term/v3/colors"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/writers"
)

type termHandler struct {
	textHandler
	levels [logs.LevelFatal + 1][]byte // 将所有的颜色进行缓存
}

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

	levels := [logs.LevelFatal + 1][]byte{}
	for l, cc := range defaultTermColors {
		if c, found := foreColors[l]; found { // 优先使用 forColors
			cc = c
		}
		levels[l] = []byte("[" + colors.Sprint(colors.Normal, cc, colors.Default, l.String()) + "]")
	}

	return &termHandler{
		w:          writers.Lock(w),
		timeLayout: timeLayout,
		attrs:      map[*logs.Logger][]byte{},
		level:      map[*logs.Logger][]byte{},
		levels:     levels,
	}
}

func (h *termHandler) Handle(e *logs.Record, l *logs.Logger) error { return h.handle(e, l) }

func (h *termHandler) Prepare(l *logs.Logger, lv logs.Level, attrs []logs.Attr) {
	buf := buffer.New(false)
	defer buf.Free()

	internal.AppendAttrsAsText(buf, attrs)
	h.attrs[l] = slices.Clone(buf.Bytes())

	buf.Reset(false)
	h.level[l] = h.levels[lv]
}
