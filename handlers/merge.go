// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"errors"

	"github.com/issue9/logs/v8"
)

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

func (h *mergeHandler) Handle(e *logs.Record, l *logs.Logger) error {
	errs := make([]error, 0, len(h.handlers))

	for _, hh := range h.handlers {
		if err := hh.Handle(e, l); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func (h *mergeHandler) Prepare(l *logs.Logger, lv logs.Level, attrs []logs.Attr) {
	for _, hand := range h.handlers {
		hand.Prepare(l, lv, attrs)
	}
}

func (h *mergeHandler) ReleasePrepare(l *logs.Logger) {
	for _, hand := range h.handlers {
		hand.ReleasePrepare(l)
	}
}
