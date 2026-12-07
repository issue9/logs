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
func NewSystem() logs.Handler {
	h, err := eventlog.New(internal.GetAppName(), "", 0, "")
	if err != nil {
		panic(err)
	}
	return h
}
