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
//
// 如果需要更多的自定义选项，可使用 [syslog.New] 方法。
func New() logs.Handler { return syslog.New(syslog.WithDialer(syslog.LocalDial)) }
