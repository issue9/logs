// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build windows

// Package eventlog 提供适配 eventlog 的 [logs.Handler]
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
	eid        uint32
	timeLayout string
	el         *eventlog.Log
}

// New 创建适配 eventlog 的 [logs.Handler] 实现
//
// 如果 host 不为空，则会使用 [eventlog.OpenRemote] 打开 EventLog 否则使用 [eventlog.Open]。
// eid 如果为 0，则会使用 0x4000_0001 代替。
// timeLayout 为时间格式，如果为空，则采用 [logs.DateMilliLayout]。
func New(source, host string, eid uint32, timeLayout string) (h logs.FreeableHandler, err error) {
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
		eid:        eid,
		timeLayout: timeLayout,

		el: el,
	}, nil
}

func (h *eventlogHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) (err error) {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()

	if e.Options().Created() {
		buf.AppendTime(e.Created, h.timeLayout).AppendBytes(' ')
	}

	if e.Options().Location() {
		buf.AppendString(e.Path).AppendBytes(':').AppendInt(int64(e.Line), 10).AppendBytes(' ')
	}

	buf.AppendFunc(e.AppendMessage)

	buf.AppendBytes(attrs...)
	buf.Modify(func(b []byte) []byte { return internal.AppendAttrsAsText(b, e.Attrs, h.timeLayout) })

	buf.AppendBytes('\n')

	return h.getLogFunc(e.Level())(h.eid, string(buf.Bytes()))
}

func (h *eventlogHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	return internal.AppendAttrsAsText(dest, attrs, h.timeLayout), nil
}

func (h *eventlogHandler) Free() { h.el.Close() }

func (h *eventlogHandler) getLogFunc(lv logs.Level) logFunc {
	switch lv {
	case logs.LevelInfo:
		return h.el.Info
	case logs.LevelWarn:
		return h.el.Warning
	case logs.LevelError:
		return h.el.Error
	case logs.LevelFatal:
		return h.el.Error
	default:
		return h.el.Info
	}
}
