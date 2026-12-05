// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build unix && !linux && !darwin

package system

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/system/syslog"
)

// New 创建适合 unix 的系统日志接口
func New() logs.Handler {
	return syslog.New(syslog.WithDialer(syslog.LocalDial))
}
