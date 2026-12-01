// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package writers 提供了一组实现 [io.Writer] 接口的结构
package writers

import (
	"io"
	"sync"
)

type WriteFunc func([]byte) (int, error)

func (f WriteFunc) Write(data []byte) (int, error) { return f(data) }

// Lock 返回一个并发安全的 writer，用于包装自身不保证线程安全的 io.Writer。
//
// 每次 Write 都持有独占锁，保证单次调用写入的内容不会与其它 goroutine 交错。
// 如果 w 已经是 Lock 的返回值，则直接返回 w，不会重复包装。
//
// NOTE: Lock 只保证 Write 的原子性，不影响 w 的其它方法（比如 Close）。
func Lock(w io.Writer) io.Writer {
	if w == nil {
		panic("参数 w 不能为空")
	}
	if _, ok := w.(*lockedWriter); ok {
		return w
	}
	return &lockedWriter{w: w}
}

type lockedWriter struct {
	w  io.Writer
	mx sync.Mutex
}

func (w *lockedWriter) Write(data []byte) (int, error) {
	w.mx.Lock()
	defer w.mx.Unlock()
	return w.w.Write(data)
}
