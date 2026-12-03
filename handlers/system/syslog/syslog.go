// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js

package syslog

import (
	"fmt"
	"net"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

// Version syslog 日志的版本号
const Version = 1

type syslogHandler struct {
	o        *options
	conn     net.Conn
	severity Severity
	attrs    []logs.Attr
}

// New 提供支持 [RFC5424] 的 syslog
//
// [RFC5424]: https://www.rfc-editor.org/rfc/rfc5424
func New(o ...Option) logs.Handler {
	return &syslogHandler{
		o:        buildOptions(o...),
		severity: SeverityInfo, // 默认输出到 info
	}
}

func (h *syslogHandler) connect() (err error) {
	h.conn, err = h.o.dialer()
	return err
}

func (h *syslogHandler) Handle(e *logs.Record) error {
	if h.conn == nil {
		if err := h.connect(); err != nil {
			return err
		}
	}

	buf := buffer.New(e.Options().Detail())
	defer buf.Free()

	h.buildMessage(buf, e)

	if _, err := h.conn.Write(buf.Bytes()); err != nil {
		h.close()
		return err
	}

	return nil
}

func (h *syslogHandler) New(lv logs.Level, attrs []logs.Attr) logs.Handler {
	p := GetSeverityByLevel(lv)
	if p == severityUndefined {
		panic(fmt.Sprintf("未找到 %v 对应的 syslog 类型", lv))
	}

	a := make([]logs.Attr, 0, len(h.attrs)+len(attrs))
	a = append(a, h.attrs...)
	a = append(a, attrs...)

	return &syslogHandler{
		o:        h.o,
		severity: p,
		attrs:    a,
	}
}

func (h *syslogHandler) Free() { h.close() }

func (h *syslogHandler) close() {
	if h.conn != nil {
		h.conn.Close()
		h.conn = nil
	}
}
