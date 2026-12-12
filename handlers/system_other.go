// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !js && !linux && !plan9 && !windows && !(unix && !darwin)

package handlers

import "github.com/issue9/logs/v8"

// NewSystem 构建写入当前系统日志的 [logs.Handler] 实现
//
// 暂时不支持当前系统，只能使用由 [WithSystemFallback] 指定的降级方案或是在未指定时 panic。
func NewSystem(o ...SystemOption) logs.Handler {
	opt := buildSystemOptions(o...)

	if opt.fallback == nil {
		panic("暂不支持")
	}
	return opt.fallback
}
