// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import "github.com/issue9/logs/v8"

type mergeHandler struct {
	handlers []logs.Handler
}

// Merge 将多个 [Handler] 合并成一个 [Handler] 接口对象
func Merge(h ...logs.Handler) logs.Handler {
	handlers := make([]logs.Handler, 0, len(h))
	for _, hh := range h {
		if h, ok := hh.(*mergeHandler); ok {
			handlers = append(handlers, h.handlers...)
		} else {
			handlers = append(handlers, hh)
		}
	}
	return &mergeHandler{handlers: handlers}
}

func (h *mergeHandler) Handle(e *logs.Record) {
	for _, hh := range h.handlers {
		hh.Handle(e)
	}
}

func (h *mergeHandler) Free() {
	for _, hh := range h.handlers {
		hh.Free()
	}
}

func (h *mergeHandler) New(detail bool, lv logs.Level, attrs []logs.Attr) logs.Handler {
	slices := make([]logs.Handler, 0, len(h.handlers))
	for _, hh := range h.handlers {
		slices = append(slices, hh.New(detail, lv, attrs))
	}
	return Merge(slices...)
}
