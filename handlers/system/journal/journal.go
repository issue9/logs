// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

package journal

import (
	"net"
	"sync"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/handlers/system/syslog"
)

const socketPath = "/run/systemd/journal/socket"

func dial() (net.Conn, error) { return net.Dial("unixgram", socketPath) }

// IsSupported 当前系统是否支持 journal 日志系统
func IsSupported() bool {
	if c, err := dial(); err == nil {
		c.Close()
		return true
	}
	return true
}

type journalHandler struct {
	priority syslog.Severity
	attrs    []logs.Attr

	root     bool
	conn     *internal.Conn
	freeOnce sync.Once
}

// New 实现了 journal 日志的 [logs.Handler] 接口
//
// NOTE: 所有字段的名称会被转换为大写。
func New() logs.Handler {
	return &journalHandler{
		priority: syslog.SeverityUndefined,

		root: true,
		conn: internal.New(dial),
	}
}

func (h *journalHandler) New(lv logs.Level, attrs []logs.Attr) logs.Handler {
	return &journalHandler{
		priority: syslog.GetSeverityByLevel(lv),
		attrs:    attrs,
		conn:     h.conn.New(),
	}
}

func (h *journalHandler) Handle(e *logs.Record) error {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()
	h.buildMessage(buf, e)
	return h.conn.Write(buf.Bytes())
}

func (h *journalHandler) Free() {
	h.freeOnce.Do(func() {
		if h.root {
			h.conn.Close()
		} else {
			h.conn.Free()
		}
	})
}
