// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build js && wasm

package system

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/system/wasmjs"
)

// New 声明用于浏览器端的 [logs.Handler] 实现
func New() logs.Handler { return wasmjs.New() }
