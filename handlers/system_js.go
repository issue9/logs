// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build js && wasm

package handlers

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/wasmjs"
)

// NewSystem 构建写入当前系统日志的 [logs.Handler] 实现
//
// 简单地将日志通过浏览器的 console.info/error 等方法输出。
//
// fallback 参数在当前系统下无用，直接给 nil 即可。
func NewSystem(fallback logs.Handler) logs.Handler { return wasmjs.New() }
