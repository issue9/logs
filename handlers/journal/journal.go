// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

// Package journal 提供适配 journal 日志的 [logs.Handler]
package journal

import (
	"net"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/handlers/syslog"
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

type journalHandler struct {
	priority map[*logs.Logger]syslog.Severity
	attrs    map[*logs.Logger][]logs.Attr
	conn     *internal.Conn
}

// New 实现了 journal 日志的 [logs.Handler] 接口
//
// NOTE: 所有字段的名称会被转换为大写。
func New() logs.Handler {
	return &journalHandler{
		priority: make(map[*logs.Logger]syslog.Severity, 10),
		conn:     internal.NewConn(dial),
		attrs:    make(map[*logs.Logger][]logs.Attr, 10),
	}
}

func (h *journalHandler) Handle(e *logs.Record, l *logs.Logger) error {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()
	h.buildMessage(buf, l, e)
	return h.conn.Write(buf.Bytes())
}

func (h *journalHandler) Prepare(l *logs.Logger, lv logs.Level, attrs []logs.Attr) {
	h.priority[l] = syslog.GetSeverityByLevel(lv)
	h.attrs[l] = attrs
}

func (h *journalHandler) ReleasePrepare(l *logs.Logger) {
	delete(h.attrs, l)
}
