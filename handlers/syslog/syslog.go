// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

// Package syslog 提供适配 [RFC5424] 的 [logs.Handler]
package syslog

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

// Version syslog 日志的版本号
const Version = 1

type syslogHandler struct {
	o *options
}

// New 提供支持 [RFC5424] 的 [logs.Handler]
//
// [RFC5424]: https://www.rfc-editor.org/rfc/rfc5424
func New(o ...Option) logs.Handler {
	return &syslogHandler{
		o: buildOptions(o...),
	}
}

func (h *syslogHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	// h.o / h.severity / h.attrs 在构造之后不再修改，可以在锁外构建报文。
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()
	h.buildMessage(buf, e, attrs, rattrs)

	return h.o.conn.Write(buf.Bytes())
}

func (h *syslogHandler) Prepare(dest []byte, attrs []logs.Attr) []byte {
	for _, attr := range attrs {
		dest = appendSDKV(dest, attr)
	}
	return dest
}
