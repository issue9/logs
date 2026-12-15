// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build js && wasm

package system

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/system/wasmjs"
)

// New 构建写入当前系统日志的 [logs.Handler] 实现
//
// 简单地将日志通过浏览器的 console.info/error 等方法输出。
func New(o ...Option) logs.Handler { return wasmjs.New() }
