// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

package system

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/system/journal"
	"github.com/issue9/logs/v8/handlers/system/syslog"
)

// New 构建写入当前系统日志的 [logs.Handler] 实现
//
// 如果支持 journal 日志就使用 [journal.New] 否则就使用 [syslog.New]。
func New(o ...Option) logs.Handler {
	if journal.IsSupported() {
		return journal.New()
	}
	return syslog.New(syslog.WithDialer(syslog.LocalDial))
}
