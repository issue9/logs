// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build darwin

package handlers

import "github.com/issue9/logs/v8"

// NewSystem 构建写入当前系统日志的 [logs.Handler] 实现
//
// 暂时不支持当前系统，如果未指定 fallback，会直接 panic 否则返回 fallback 作为默认实现。
func NewSystem(fallback logs.Handler) logs.Handler {
	if fallback == nil {
		panic("暂不支持")
	}
	return fallback
}
