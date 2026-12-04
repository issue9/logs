// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build windows

package eventlog

import (
	"golang.org/x/sys/windows/svc/eventlog"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
)

type logFunc = func(uint32, string) error

const defaultEventID uint32 = 0x4000_0001

type eventlogHandler struct {
	el         *eventlog.Log
	log        logFunc
	eid        uint32
	timeLayout string
	attrs      []byte // 缓存的属性列表
	closed     bool
}

// New 创建适配 eventlog 的 [logs.Handler] 实现
//
// 如果 host 不为空，则会使用 [eventlog.OpenRemote] 打开 EventLog 否则使用 [eventlog.Open]。
// eid 如果为 0，则会使用 0x4000_0001 代替。
// timeLayout 为时间格式，如果为空，则采用 [logs.DateMilliLayout]。
func New(source, host string, eid uint32, timeLayout string) (h logs.Handler, err error) {
	if eid == 0 {
		eid = defaultEventID
	}

	if timeLayout == "" {
		timeLayout = logs.DateMilliLayout
	}

	var el *eventlog.Log
	if host != "" {
		el, err = eventlog.OpenRemote(host, source)
	} else {
		el, err = eventlog.Open(source)
	}
	if err != nil {
		return nil, err
	}

	return &eventlogHandler{
		el:         el,
		timeLayout: timeLayout,
		eid:        eid,
	}, nil
}

func (w *eventlogHandler) Handle(e *logs.Record) (err error) {
	buf := buffer.New(false)
	defer buf.Free()

	if e.Options().Created() {
		buf.AppendBytes(' ').AppendTime(e.Created, w.timeLayout).AppendBytes(' ')
	}

	if e.Options().Location() {
		buf.AppendBytes(' ').AppendString(e.Path).AppendBytes(':').AppendInt(int64(e.Line), 10).AppendBytes(' ')
	}

	buf.AppendFunc(e.AppendMessage)

	buf.AppendBytes(w.attrs...)
	internal.AppendAttrsAsText(buf, e.Attrs)

	buf.AppendBytes('\n')

	return w.log(w.eid, string(buf.Bytes()))
}

func (w *eventlogHandler) New(lv logs.Level, attrs []logs.Attr) logs.Handler {
	buf := buffer.New(false)
	defer buf.Free()

	internal.AppendAttrsAsText(buf, attrs)

	return &eventlogHandler{
		el:    w.el,
		log:   w.getLogFunc(lv),
		eid:   w.eid,
		attrs: buf.Bytes(),
	}
}

func (w *eventlogHandler) Free() {
	if !w.closed {
		w.closed = true
		w.el.Close()
	}
}

func (w *eventlogHandler) getLogFunc(lv logs.Level) logFunc {
	switch lv {
	case logs.LevelInfo:
		return w.el.Info
	case logs.LevelWarn:
		return w.el.Warning
	case logs.LevelError:
		return w.el.Error
	case logs.LevelFatal:
		return w.el.Error
	default:
		return w.el.Info
	}
}
