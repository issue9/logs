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
	indexes  []int // 记录处个 Handler.Prepare 返回的尺寸大小
}

type dispatchHandler struct {
	handlers [logs.LevelFatal + 1]logs.Handler
	indexes  [logs.LevelFatal + 1]int // 记录处个 Handler.Prepare 返回的尺寸大小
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

	return &mergeHandler{
		handlers: handlers,
		indexes:  make([]int, len(handlers)), // 保持与 handlers 相同大小
	}
}

// Dispatch 根据 [Level] 派发到不同的 [Handler] 对象
func Dispatch(d map[logs.Level]logs.Handler) logs.Handler {
	handlers := [logs.LevelFatal + 1]logs.Handler{}
	for lv := range logs.LevelFatal + 1 {
		if h, found := d[lv]; found && h != nil {
			handlers[lv] = h
			continue
		}
		panic("Dispatch: 需指定所有 Level 对应的对象")
	}

	return &dispatchHandler{
		handlers: handlers,
		indexes:  [logs.LevelFatal + 1]int{},
	}
}

func (h *mergeHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	errs := make([]error, 0, len(h.handlers))

	for index, hand := range h.handlers {
		h.indexes[index] = len(dest)
		var err error
		if dest, err = hand.Prepare(dest, attrs); err != nil {
			errs = append(errs, err)
		}
	}

	return dest, errors.Join(errs...)
}

func (h *dispatchHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	errs := make([]error, 0, len(h.handlers))

	for index, hand := range h.handlers {
		h.indexes[index] = len(dest)
		var err error
		if dest, err = hand.Prepare(dest, attrs); err != nil {
			errs = append(errs, err)
		}
	}

	return dest, errors.Join(errs...)
}

func (h *mergeHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	errs := make([]error, 0, len(h.handlers))

	for index, hh := range h.handlers {
		var a []byte
		if index >= len(h.handlers)-1 {
			a = attrs[h.indexes[index]:]
		} else {
			a = attrs[h.indexes[index]:h.indexes[index+1]]
		}
		errs = append(errs, hh.Handle(e, a, rattrs))
	}

	return errors.Join(errs...)
}

func (h *dispatchHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	errs := make([]error, 0, len(h.handlers))

	for index, hand := range h.handlers {
		lv := logs.Level(index)
		if lv == e.Level() {
			var a []byte
			if lv >= logs.LevelFatal {
				a = attrs[h.indexes[index]:]
			} else {
				a = attrs[h.indexes[index]:h.indexes[index+1]]
			}
			errs = append(errs, hand.Handle(e, a, rattrs))
		}
	}

	return errors.Join(errs...)
}
