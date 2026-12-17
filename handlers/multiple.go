// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"encoding/binary"
	"errors"

	"github.com/issue9/localeutil"

	"github.com/issue9/logs/v8"
)

const segmentLenSize = 4

var errInvalidPreparedAttrs = localeutil.Error("Invalid prepare attribute data")

// 读取并校验第 index 个子 Handler 的片段长度。
// 调用方需保证 len(attrs) >= 头部长度且 pos <= len(attrs)。
func readSegmentLen(attrs []byte, index, pos int) (int, error) {
	segLen := uint64(binary.LittleEndian.Uint32(attrs[index*segmentLenSize:]))
	if segLen > uint64(len(attrs)-pos) {
		return 0, errInvalidPreparedAttrs
	}
	return int(segLen), nil
}

// 依次为每个子 Handler 预留并填写长度前缀，再调用其 Prepare 方法。
func prepareSegments(dest []byte, attrs []logs.Attr, handlers []logs.Handler) ([]byte, error) {
	headerStart := len(dest)
	dest = append(dest, make([]byte, len(handlers)*segmentLenSize)...) // 预留出长度信息

	errs := make([]error, 0, len(handlers))
	for index, hand := range handlers {
		segStart := len(dest)
		var err error
		if hand == nil {
			binary.LittleEndian.PutUint32(dest[headerStart+index*segmentLenSize:], 0)
			continue
		}
		if dest, err = hand.Prepare(dest, attrs); err != nil {
			errs = append(errs, err)
		}
		binary.LittleEndian.PutUint32(dest[headerStart+index*segmentLenSize:], uint32(len(dest)-segStart)) // 预留位置填入长度信息
	}

	return dest, errors.Join(errs...)
}

type mergeHandler struct {
	handlers []logs.Handler
}

type dispatchHandler struct {
	handlers [logs.LevelFatal + 1]logs.Handler
}

// Merge 将多个 [Handler] 合并成一个 [Handler] 接口对象
//
// h 的资源也由创建的实例管理。
//
// NOTE: h 的值可能指向同一个值，一定要保证这些实例的 Free 是幂等的。
func Merge(h ...logs.Handler) logs.Handler {
	handlers := make([]logs.Handler, 0, len(h))
	for _, hh := range h {
		if hh == nil {
			continue
		}

		if hhh, ok := hh.(*mergeHandler); ok {
			handlers = append(handlers, hhh.handlers...)
		} else {
			handlers = append(handlers, hh)
		}
	}

	return &mergeHandler{handlers: handlers}
}

// Dispatch 根据 [Level] 派发到不同的 [Handler] 对象
//
// 未出现在 d 中或值为 nil 的日志级别不会被输出。d 键值的资源也由当前对象管理。
//
// NOTE: d 的键值可能指向同一个值，一定要保证这些实例的 Free 是幂等的。
func Dispatch(d map[logs.Level]logs.Handler) logs.Handler {
	handlers := [logs.LevelFatal + 1]logs.Handler{}
	for lv := range logs.LevelFatal + 1 {
		if h, found := d[lv]; found {
			handlers[lv] = h
		}
	}

	return &dispatchHandler{handlers: handlers}
}

func (h *mergeHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	return prepareSegments(dest, attrs, h.handlers)
}

func (h *dispatchHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	return prepareSegments(dest, attrs, h.handlers[:])
}

func (h *mergeHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	headerSize := len(h.handlers) * segmentLenSize
	if len(attrs) < headerSize {
		return errInvalidPreparedAttrs
	}

	pos := headerSize
	errs := make([]error, 0, len(h.handlers))
	for index, hand := range h.handlers {
		segLen, err := readSegmentLen(attrs, index, pos)
		if err != nil {
			return err
		}
		end := pos + segLen
		errs = append(errs, hand.Handle(e, attrs[pos:end], rattrs))
		pos = end
	}

	return errors.Join(errs...)
}

func (h *dispatchHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	headerSize := len(h.handlers) * segmentLenSize
	if len(attrs) < headerSize {
		return errInvalidPreparedAttrs
	}

	lv := e.Level()
	if !logs.IsValidLevel(lv) {
		return nil
	}

	pos := headerSize
	for index := 0; index <= int(lv); index++ {
		segLen, err := readSegmentLen(attrs, index, pos)
		if err != nil {
			return err
		}
		if index == int(lv) {
			if hand := h.handlers[lv]; hand != nil {
				return hand.Handle(e, attrs[pos:pos+segLen], rattrs)
			}
			return nil
		}
		pos += segLen
	}

	return nil
}

func (h *mergeHandler) Free() {
	for _, hh := range h.handlers {
		hh.Free()
	}
}

func (h *dispatchHandler) Free() {
	for _, hh := range h.handlers {
		if hh != nil {
			hh.Free()
		}
	}
}
