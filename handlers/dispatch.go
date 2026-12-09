// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"errors"

	"github.com/issue9/logs/v8"
)

type dispatchHandler struct {
	handlers []logs.Handler
}

// Dispatch 根据 [Level] 派发到不同的 [Handler] 对象
//
// 返回对象的 [Handler.New] 方法会根据其传递的 Level 参数从 d 中选择一个相应的对象返回。
func Dispatch(d map[logs.Level]logs.Handler) logs.Handler {
	handlers := make([]logs.Handler, logs.LevelFatal+1)

	for lv := range logs.LevelFatal + 1 {
		if h, found := d[lv]; found && h != nil {
			handlers[lv] = h
			continue
		}
		panic("Dispatch: 需指定所有 Level 对应的对象")
	}

	return &dispatchHandler{handlers: handlers}
}

func (h *dispatchHandler) Prepare(l *logs.Logger, lv logs.Level, attrs []logs.Attr) {
	for _, hand := range h.handlers {
		hand.Prepare(l, lv, attrs)
	}
}

func (h *dispatchHandler) ReleasePrepare(l *logs.Logger) {
	for _, hand := range h.handlers {
		hand.ReleasePrepare(l)
	}
}

func (h *dispatchHandler) Handle(e *logs.Record, l *logs.Logger) error {
	errs := make([]error, 0, len(h.handlers))
	for lv, hand := range h.handlers {
		if logs.Level(lv) == l.Level() {
			errs = append(errs, hand.Handle(e, l))
		}
	}
	return errors.Join(errs...)
}
