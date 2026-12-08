// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build windows

// Package eventlog 提供适配 eventlog 的 [logs.Handler]
package eventlog

import (
	"sync"

	"golang.org/x/sys/windows/svc/eventlog"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
)

type logFunc = func(uint32, string) error

const defaultEventID uint32 = 0x4000_0001

var handlerPool = &sync.Pool{New: func() any { return &eventlogHandler{attrs: []byte{}} }}

type eventlogHandler struct {
	eid        uint32
	timeLayout string
	attrs      []byte // 缓存的属性列表

	el     *eventlog.Log // 非根元素为 nil
	log    logFunc
	isFree bool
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
		timeLayout: timeLayout,
		eid:        eid,

		el: el,
	}, nil
}

func (h *eventlogHandler) isRoot() bool { return h.el != nil }

func (h *eventlogHandler) Handle(e *logs.Record) (err error) {
	buf := buffer.New(false)
	defer buf.Free()

	if e.Options().Created() {
		buf.AppendBytes(' ').AppendTime(e.Created, h.timeLayout).AppendBytes(' ')
	}

	if e.Options().Location() {
		buf.AppendBytes(' ').AppendString(e.Path).AppendBytes(':').AppendInt(int64(e.Line), 10).AppendBytes(' ')
	}

	buf.AppendFunc(e.AppendMessage)

	buf.AppendBytes(h.attrs...)
	internal.AppendAttrsAsText(buf, e.Attrs)

	buf.AppendBytes('\n')

	return h.log(h.eid, string(buf.Bytes()))
}

func (h *eventlogHandler) New(lv logs.Level, attrs []logs.Attr) logs.Handler {
	buf := buffer.New(false)
	defer buf.Free()
	internal.AppendAttrsAsText(buf, attrs)

	hh := handlerPool.Get().(*eventlogHandler)
	hh.log = h.getLogFunc(lv)
	hh.eid = h.eid
	hh.attrs = append(hh.attrs, buf.Bytes()...) // buf 会放回池中，不能直接使用
	hh.el = nil
	hh.isFree = false
	return hh
}

func (h *eventlogHandler) Free() {
	if !h.isFree {
		h.isFree = true
		h.attrs = h.attrs[:0]
		if h.isRoot() {
			h.el.Close()
		}
		handlerPool.Put(h)
	}
}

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
