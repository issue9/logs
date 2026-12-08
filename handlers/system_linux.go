// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

package handlers

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/journal"
	"github.com/issue9/logs/v8/handlers/syslog"
)

// NewSystem 构建写入当前系统日志的 [logs.Handler] 实现
//
// 如果支持 journal 日志就使用 [journal.New] 否则就使用 [syslog.New]。
//
// fallback 参数在当前系统下无用，直接给 nil 即可。
func NewSystem(fallback logs.Handler) logs.Handler {
	if journal.IsSupported() {
		return journal.New()
	}
	return syslog.New(syslog.WithDialer(syslog.LocalDial))
}
