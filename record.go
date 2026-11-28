// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"runtime"
	"sync"
	"time"

	"github.com/issue9/localeutil"
	"golang.org/x/xerrors"
)

var recordPool = &sync.Pool{New: func() any { return &Record{} }}

type (
	// Record 单条日志输出时产生的数据
	//
	// NOTE: 该对象只能由 [Logs.NewRecord] 生成。
	Record struct {
		logs *Logs

		// AppendCreated 添加字符串类型的日志创建时间
		//
		// 可能为空，根据 [Logs.CreatedFormat] 是否为空决定。
		AppendCreated BufferFunc

		// AppendMessage 向日志中添加字符串类型的日志消息
		//
		// 这是每一条日志的主消息，不会为空。
		AppendMessage BufferFunc

		// AppendLocation 添加字符串类型的日志触发位置信息
		//
		// 可能为空，根据 [Logs.HasLocation] 决定。
		AppendLocation BufferFunc

		// 额外的数据，比如由 [Output.With] 添加的数据。
		Attrs []Attr
	}

	Attr struct {
		K string
		V any
	}
)

func (logs *Logs) NewRecord() *Record {
	e := recordPool.Get().(*Record)

	if e.Attrs != nil {
		e.Attrs = e.Attrs[:0]
	}
	e.AppendLocation = nil
	e.AppendMessage = nil
	e.AppendCreated = nil
	e.logs = logs

	return e
}

// depth 表示调用，1 表示调用此方法的位置；
func (e *Record) initLocationCreated(depth int) *Record {
	if e.logs.HasLocation() {
		_, p, l, _ := runtime.Caller(depth)
		e.AppendLocation = func(b *Buffer) {
			b.AppendString(p).AppendBytes(':').AppendInt(int64(l), 10)
		}
	}

	if e.logs.createdFormat != "" {
		t := time.Now() // 必须是当前时间，而不是放在 AppendCreated 中获取的时间。
		e.AppendCreated = func(b *Buffer) { b.AppendTime(t, e.logs.createdFormat) }
	}

	return e
}

func (e *Record) with(name string, val any) *Record {
	switch v := val.(type) {
	case localeutil.Stringer:
		e.Attrs = append(e.Attrs, Attr{K: name, V: v.LocaleString(e.logs.printer)})
	case Marshaler:
		e.Attrs = append(e.Attrs, Attr{K: name, V: v.MarshalLog()})
	default:
		e.Attrs = append(e.Attrs, Attr{K: name, V: v})
	}
	return e
}

// DepthError 输出 error 类型的内容到日志
//
// depth 表示调用，2 表示调用此方法的位置；
//
// 如果 [Logs.HasLocation] 为 false，那么 depth 将不起实际作用。
func (e *Record) DepthError(depth int, err error) *Record {
	if err == nil {
		panic("参数 err 不能为空")
	}

	switch ee := err.(type) {
	case xerrors.Formatter:
		e.AppendMessage = func(b *Buffer) { AppendError(e.logs.printer, b, ee) }
	case localeutil.Stringer:
		if pp := e.logs.printer; pp != nil {
			e.AppendMessage = func(b *Buffer) { b.AppendString(ee.LocaleString(pp)) }
		} else { // ee 必然是实现了 error 接口的
			e.AppendMessage = func(b *Buffer) { b.AppendString(err.Error()) }
		}
	default:
		e.AppendMessage = func(b *Buffer) { b.AppendString(err.Error()) }
	}

	return e.initLocationCreated(depth)
}

// DepthLocaleString 输出 [localeutil.Stringer]  类型的内容到日志
//
// depth 表示调用，2 表示调用此方法的位置；
//
// 如果 [Logs.HasLocation] 为 false，那么 depth 将不起实际作用。
func (e *Record) DepthLocaleString(depth int, s localeutil.Stringer) *Record {
	e.AppendMessage = func(b *Buffer) { b.AppendString(s.LocaleString(e.logs.printer)) }
	return e.initLocationCreated(depth)
}

// AppendError 将 ef 写入 b
func AppendError(p *localeutil.Printer, b *Buffer, ef xerrors.Formatter) {
	err := ef.FormatError(b)
	for err != nil {
		switch e2 := err.(type) {
		case xerrors.Formatter:
			err = e2.FormatError(b)
		case localeutil.Stringer:
			if p != nil {
				b.AppendString(e2.LocaleString(p))
			} else { // e2 必然是实现了 error 接口的
				b.AppendString(e2.(error).Error())
			}
			return
		default:
			b.AppendString(e2.Error())
			return
		}
	}
}

// DepthString 输出字符串类型的内容到日志
//
// depth 表示调用，2 表示调用此方法的位置；
//
// 如果 [Logs.HasLocation] 为 false，那么 depth 将不起实际作用。
func (e *Record) DepthString(depth int, s string) *Record {
	e.AppendMessage = func(b *Buffer) { b.AppendString(s) }
	return e.initLocationCreated(depth)
}

// DepthPrint 输出任意类型的内容到日志
//
// depth 表示调用，2 表示调用此方法的位置；
//
// 如果 [Logs.HasLocation] 为 false，那么 depth 将不起实际作用。
func (e *Record) DepthPrint(depth int, v ...any) *Record {
	replaceLocaleString(e.logs.printer, v)
	e.AppendMessage = func(b *Buffer) { b.Append(v...) }
	return e.initLocationCreated(depth)
}

// DepthPrintf 输出任意类型的内容到日志
//
// depth 表示调用，2 表示调用此方法的位置；
//
// 如果 [Logs.HasLocation] 为 false，那么 depth 将不起实际作用。
//
// NOTE: 不会对内容进行翻译，否则对于字符串类型的枚举类型可能会输出意想不到的内容，
// 如果需要翻译内容，可以调用 [Record.DepthLocaleString]。
func (e *Record) DepthPrintf(depth int, format string, v ...any) *Record {
	replaceLocaleString(e.logs.printer, v)
	e.AppendMessage = func(b *Buffer) { b.Appendf(format, v...) }
	return e.initLocationCreated(depth)
}

func (e *Record) DepthBuffer(depth int, f BufferFunc) *Record {
	e.AppendMessage = f
	return e.initLocationCreated(depth)
}

// Output 输出当前记录到日志
func (e *Record) Output(l *Logger) {
	l.Handler().Handle(e)
	if len(e.Attrs) < 32 {
		recordPool.Put(e)
	}
}

func replaceLocaleString(p *localeutil.Printer, v []any) {
	if p == nil {
		return
	}

	for i, val := range v {
		if ls, ok := val.(localeutil.Stringer); ok {
			v[i] = ls.LocaleString(p)
		}
	}
}
