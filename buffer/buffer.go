// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package buffer 提供针对 []byte 的复用对象
package buffer

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/issue9/localeutil"
	"golang.org/x/xerrors"
)

var buffersPool = &sync.Pool{New: func() any { return &Buffer{data: make([]byte, 0, 256)} }}

// Buffer []byte 复用对象池
//
// 同时实现了 [xerrors.Printer] 接口。
// [Handler] 接口的实现中可能需要用到此对象。
type Buffer struct {
	data   []byte
	detail bool
	isFree bool
}

// BufferFunc 定义修改 [Buffer] 的方法
type BufferFunc = func(*Buffer)

// New 声明 [Buffer] 对象
//
// detail 是否打印错误信息的调用堆栈；
func New(detail bool) *Buffer { return buffersPool.Get().(*Buffer).Reset(detail) }

func (w *Buffer) Reset(detail bool) *Buffer {
	w.isFree = false
	w.data = w.data[:0]
	w.detail = detail
	return w
}

func (w *Buffer) Write(b []byte) (int, error) {
	w.AppendBytes(b...)
	return len(b), nil
}

func (w *Buffer) AppendString(s string) *Buffer {
	w.data = append(w.data, s...)
	return w
}

func (w *Buffer) AppendBytes(b ...byte) *Buffer {
	w.data = append(w.data, b...)
	return w
}

func (w *Buffer) AppendFloat(n float64, fmt byte, prec, bitSize int) *Buffer {
	w.data = strconv.AppendFloat(w.data, n, fmt, prec, bitSize)
	return w
}

func (w *Buffer) AppendInt(n int64, base int) *Buffer {
	w.data = strconv.AppendInt(w.data, n, base)
	return w
}

func (w *Buffer) AppendUint(n uint64, base int) *Buffer {
	w.data = strconv.AppendUint(w.data, n, base)
	return w
}

func (w *Buffer) AppendTime(t time.Time, layout string) *Buffer {
	w.data = t.AppendFormat(w.data, layout)
	return w
}

// AppendError 将错误信息写入到当前实例中
func (w *Buffer) AppendError(p *localeutil.Printer, ef xerrors.Formatter) *Buffer {
	err := ef.FormatError(w)
	for err != nil {
		switch e2 := err.(type) {
		case xerrors.Formatter:
			err = e2.FormatError(w)
		case localeutil.Stringer:
			if ap, ok := e2.(localeutil.Appender); ok {
				w.data = ap.Append(w.data, p)
			} else {
				w.AppendString(e2.LocaleString(p))
			}
			return w
		default:
			w.AppendString(e2.Error())
			return w
		}
	}

	return w
}

func (w *Buffer) Append(v ...any) *Buffer {
	w.data = fmt.Append(w.data, v...)
	return w
}

func (w *Buffer) Appendf(format string, v ...any) *Buffer {
	w.data = fmt.Appendf(w.data, format, v...)
	return w
}

func (w *Buffer) Appendln(v ...any) *Buffer {
	w.data = fmt.Appendln(w.data, v...)
	return w
}

func (w *Buffer) AppendBuffer(b *Buffer) *Buffer { return w.AppendBytes(b.data...) }

// AppendFunc 应用函数 f
//
// f 函数的参数即为当前实例
func (w *Buffer) AppendFunc(f BufferFunc) *Buffer {
	f(w)
	return w
}

// Modify 对内容作出修改
//
// f 函数的参数即为当前实例
func (w *Buffer) Modify(f func([]byte) []byte) *Buffer {
	w.data = f(w.data)
	return w
}

func (w *Buffer) Print(v ...any) { w.data = fmt.Append(w.data, v...) }

func (w *Buffer) Printf(f string, v ...any) { w.data = fmt.Appendf(w.data, f, v...) }

func (w *Buffer) Println(v ...any) { w.data = fmt.Appendln(w.data, v...) }

func (w *Buffer) Detail() bool { return w.detail }

func (w *Buffer) Bytes() []byte { return w.data }

func (w *Buffer) Len() int { return len(w.data) }

func (w *Buffer) Free() {
	const buffersPoolMaxSize = 1 << 10
	if !w.isFree && cap(w.data) < buffersPoolMaxSize {
		w.isFree = true
		buffersPool.Put(w)
	}
}
