// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"fmt"

	"github.com/issue9/logs/v8"
)

type dispatchHandler struct {
	handlers map[logs.Level]logs.Handler
}

// Dispatch 根据 [Level] 派发到不同的 [Handler] 对象
//
// 返回对象的 [Handler.New] 方法会根据其传递的 Level 参数从 d 中选择一个相应的对象返回。
func Dispatch(d map[logs.Level]logs.Handler) logs.Handler {
	for lv := range logs.LevelFatal + 1 {
		if h, found := d[lv]; !found || h == nil {
			panic("Dispatch: 需指定所有 Level 对应的对象")
		}
	}

	return &dispatchHandler{handlers: d}
}

func (h *dispatchHandler) New(detail bool, lv logs.Level, attrs []logs.Attr) logs.Handler {
	if hh, found := h.handlers[lv]; found {
		return hh.New(detail, lv, attrs)
	}
	panic(fmt.Sprintf("无效的 lv 参数：%v", lv)) // 由 [NewDispatchHandler] 确保不会执行到此
}

func (h *dispatchHandler) Handle(e *logs.Record) error { panic("不支持该功能") }
func (h *dispatchHandler) Free()                       {}
