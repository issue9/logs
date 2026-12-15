// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build windows

package system

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/handlers/system/eventlog"
)

// New 构建写入当前系统日志的 [logs.Handler] 实现
//
// 底层使用 [eventlog.New]，source 会采用可执行文件的文件名。
// 如果无法正确创建 eventlog，则会使用由 [WithFallback] 指定的降级方案或是在未指定时 panic。
func New(o ...Option) logs.Handler {
	opt := buildOptions(o...)

	h, err := eventlog.New(internal.GetAppName(), "", 0, "")
	if err != nil {
		if opt.fallback != nil {
			return opt.fallback
		}
		panic(err)
	}
	return h
}
