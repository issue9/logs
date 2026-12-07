// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build darwin

package handlers

import "github.com/issue9/logs/v8"

// NewSystem 构建写入当前系统日志的 [logs.Handler] 实现
//
// 暂时不支持 macOS 和 plan9，会直接 panic。
func NewSystem() logs.Handler { panic("暂不支持") }
