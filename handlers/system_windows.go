// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build windows

package handlers

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/eventlog"
	"github.com/issue9/logs/v8/handlers/internal"
)

// NewSystem 构建写入当前系统日志的 [logs.Handler] 实现
//
// 底层使用 [eventlog.New]，source 会采用可执行文件的文件名。
// 如果无法正确创建 eventlog，则会使用由 [WithSystemFallback] 指定的降级方案或是在未指定时 panic。
func NewSystem(o ...SystemOption) logs.Handler {
	opt := buildSystemOptions(o...)

	h, err := eventlog.New(internal.GetAppName(), "", 0, "")
	if err != nil {
		if opt.fallback != nil {
			return opt.fallback
		}
		panic(err)
	}
	return h
}
