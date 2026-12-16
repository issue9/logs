// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

// Package journal 提供适配 journal 日志的 [logs.Handler]
package journal

import (
	"net"
	"strconv"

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

type journalHandler struct {
	priorities [logs.LevelFatal + 1][]byte
	conn       *internal.Conn
}

// New 实现了 journal 日志的 [logs.Handler] 接口
//
// NOTE: 所有字段的名称会被转换为大写。
func New() logs.FreeableHandler {
	h := &journalHandler{conn: internal.NewConn(dial)}

	for lv := range logs.LevelFatal + 1 {
		h.priorities[lv] = appendString(make([]byte, 0, 10), "PRIORITY", strconv.Itoa(syslog.GetSeverityByLevel(lv)))
	}

	return h
}

func (h *journalHandler) Handle(e *logs.Record, attrs []byte, _ []logs.Attr) error {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()

	h.buildMessage(buf, e, attrs)
	return h.conn.Write(buf.Bytes())
}

func (h *journalHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	return h.buildAttrs(dest, attrs), nil
}

func (h *journalHandler) Free() { h.conn.Close() }
