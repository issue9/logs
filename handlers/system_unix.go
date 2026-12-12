// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build unix && !linux && !darwin

package handlers

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/syslog"
)

// NewSystem 构建写入当前系统日志的 [logs.Handler] 实现
//
// 如果需要更多的自定义选项，可使用 [syslog.New] 方法。
func NewSystem(o ...SystemOption) logs.Handler {
	return syslog.New(syslog.WithDialer(syslog.LocalDial))
}
