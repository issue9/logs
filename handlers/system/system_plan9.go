// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build plan9

package system

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
	"github.com/issue9/logs/v8/handlers/internal"
	"github.com/issue9/logs/v8/writers"
)

const maxSize = 1024 * 1024 * 10

// New 构建写入当前系统日志的 [logs.Handler] 实现
//
// plan9 系统只是简单地将文本写入 /var/log 目录下，文件名为当前应用的应用名称。
// 在无法创建日志对象时，则会使用由 [WithFallback] 指定的降级方案或是在未指定时 panic。
func New(o ...Option) logs.Handler {
	opt := buildOptions(o...)

	w, err := writers.NewRotate(internal.GetAppName(), ".log", "/var/log/", maxSize)

	if err != nil {
		if opt.fallback != nil {
			return opt.fallback
		}
		panic(err)
	}

	return &freeHandler{
		Handler: handlers.NewText(w),
		free:    func() { w.Close() },
	}
}

// 将 logs.Handler 包装成 [logs.Handler]
type freeHandler struct {
	logs.Handler
	free func()
}

func (h *freeHandler) Free() { h.free() }
