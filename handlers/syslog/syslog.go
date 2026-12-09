// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

// Package syslog 提供适配 [RFC5424] 的 [logs.Handler]
package syslog

import (
	"fmt"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

// Version syslog 日志的版本号
const Version = 1

type syslogHandler struct {
	o          *options
	severities map[*logs.Logger]Severity
	attrs      map[*logs.Logger][]logs.Attr
}

// New 提供支持 [RFC5424] 的 [logs.Handler]
//
// [RFC5424]: https://www.rfc-editor.org/rfc/rfc5424
func New(o ...Option) logs.Handler {
	return &syslogHandler{
		o:          buildOptions(o...),
		severities: make(map[*logs.Logger]Severity, 5),
		attrs:      make(map[*logs.Logger][]logs.Attr, 5),
	}
}

func (h *syslogHandler) Handle(e *logs.Record, l *logs.Logger) error {
	// h.o / h.severity / h.attrs 在构造之后不再修改，可以在锁外构建报文。
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()
	h.buildMessage(buf, l, e)

	return h.o.conn.Write(buf.Bytes())
}

func (h *syslogHandler) Prepare(l *logs.Logger, lv logs.Level, attrs []logs.Attr) {
	s := GetSeverityByLevel(lv)
	if s == SeverityUndefined {
		panic(fmt.Sprintf("未找到 %v 对应的 syslog 类型", lv))
	}
	h.severities[l] = s
	h.attrs[l] = attrs
}

func (h *syslogHandler) ReleasePrepare(l *logs.Logger) {
	delete(h.attrs, l)
}
