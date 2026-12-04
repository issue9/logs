// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

package system

import (
	"net"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/system/journal"
	"github.com/issue9/logs/v8/handlers/system/syslog"
)

// New 创建适合 linux 的系统日志接口
func New() logs.Handler {
	if journal.IsSupported() {
		return journal.New()
	}

	return syslog.New(syslog.WithDialer(func() (net.Conn, error) { return net.Dial("unixgram", "/dev/log") }))
}
