// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import "github.com/issue9/logs/v8"

type nopHandler struct{}

var nop = nopHandler{}

// NewNop 构建一个不写入任何对象的 [logs.Handler] 实现
func NewNop() logs.Handler                                         { return nop }
func (h nopHandler) Handle(*logs.Record, *logs.Logger) error       { return nil }
func (h nopHandler) Prepare(*logs.Logger, logs.Level, []logs.Attr) {}
func (h nopHandler) ReleasePrepare(*logs.Logger)                   {}
