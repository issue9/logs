// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

// Package journal 提供适配 journal 日志的 [logs.Handler]
package journal

import (
	"net"
	"sync"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/handlers/system/syslog"
)

func dial() (net.Conn, error) { return net.Dial("unixgram", "/run/systemd/journal/socket") }

// IsSupported 当前系统是否支持 journal 日志系统
func IsSupported() bool {
	if c, err := dial(); err == nil {
		c.Close()
		return true
	}
	return false
}

var handlerPool = &sync.Pool{New: func() any { return &journalHandler{attrs: []logs.Attr{}} }}

type journalHandler struct {
	priority syslog.Severity // 根 Handler 不参与输出，用 [SeverityUndefined] 作标记，同时用来判断是否为根对象。
	attrs    []logs.Attr
	conn     *internal.Conn
	isFree   bool
}

// New 实现了 journal 日志的 [logs.Handler] 接口
//
// NOTE: 所有字段的名称会被转换为大写。
func New() logs.Handler {
	return &journalHandler{
		priority: syslog.SeverityUndefined,
		conn:     internal.New(dial),
	}
}

func (h *journalHandler) isRoot() bool { return h.priority == syslog.SeverityUndefined }

func (h *journalHandler) New(lv logs.Level, attrs []logs.Attr) logs.Handler {
	hh := handlerPool.Get().(*journalHandler)

	hh.priority = syslog.GetSeverityByLevel(lv)
	hh.conn = h.conn.New()
	hh.isFree = false
	hh.attrs = hh.attrs[:0]
	hh.attrs = append(hh.attrs, h.attrs...)
	hh.attrs = append(hh.attrs, attrs...)
	return hh
}

func (h *journalHandler) Handle(e *logs.Record) error {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()
	h.buildMessage(buf, e)
	return h.conn.Write(buf.Bytes())
}

func (h *journalHandler) Free() {
	if !h.isFree {
		if h.isRoot() {
			h.conn.Close()
			return
		} else {
			h.conn.Free()
		}

		h.isFree = true
		handlerPool.Put(h)
	}
}
