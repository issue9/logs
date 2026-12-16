// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

// Package syslog 提供适配 [RFC5424] 的 [logs.Handler]
package syslog

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/internal"
)

// Version syslog 日志的版本号
const Version = 1

type syslogHandler struct {
	dialer       Dialer
	hostname     string
	appName      string
	procIDName   string
	msgIDName    string
	sdid         string
	facility     Facility
	octetCounted bool
	conn         *internal.Conn
}

// New 提供支持 [RFC5424] 的 [logs.Handler]
//
// [RFC5424]: https://www.rfc-editor.org/rfc/rfc5424
func New(o ...Option) logs.FreeableHandler { return buildOptions(o...) }

func (h *syslogHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()
	h.buildMessage(buf, e, attrs, rattrs)
	return h.conn.Write(buf.Bytes())
}

func (h *syslogHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	for _, attr := range attrs {
		dest = appendSDKV(dest, attr)
	}
	return dest, nil
}

func (h *syslogHandler) Free() { h.conn.Close() }
