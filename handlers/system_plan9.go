// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build plan9

package handlers

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/writers"
)

const maxSize = 1024 * 1024 * 10

// NewSystem 构建写入当前系统日志的 [logs.Handler] 实现
//
// plan9 系统只是简单地将文本写入 /var/log 目录下，文件名为当前应用的应用名称。
// 在无法创建日志对象时，会降级使用 fallback，如果 fallback 为空则直接 panic。
func NewSystem(fallback logs.Handler) logs.Handler {
	w, err := writers.NewRotate(internal.GetAppName(), ".log", "/var/log/", maxSize)
	if err != nil {
		if fallback != nil {
			return fallback
		}
		panic(err)
	}
	return NewText(w, "")
}
