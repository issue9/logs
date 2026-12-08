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

	"github.com/issue9/logs/v8/buffer"
)

var recordPool = &sync.Pool{New: func() any { return &Record{} }}

type (
	// Record 单条日志输出时产生的数据
	//
	// NOTE: 该对象只能由 [Logger.NewRecord] 生成。
	Record struct {
		// Created 生成日志的时间
		//
		// 零值也是有效的值，需要根据 [Options.Created] 决定当前值是否有效。
		Created time.Time

		// 抛出日志的位置
		//
		// 由 [Options.Location] 决定该值是否有效
		Path string

		// 抛出日志的行数
		//
		// 由 [Options.Location] 决定该值是否有效
		Line int

		// AppendMessage 向日志中添加字符串类型的日志消息
		//
		// 这是每一条日志的主消息，不会为空。
		AppendMessage buffer.BufferFunc

		// Attrs 由 [Record.With] 添加额外的数据
		//
		// Attr.V 已经被转换过，不可能为 [AttrMarshaler] 或 [localeutil.Stringer] 类型。
		Attrs []Attr

		logger *Logger
		isFree bool
	}

	Attr struct {
		// K 为属性的名称
		//
		// 该值在不同的 [logs.Handler] 中会有不同的约束。
		// 比如在 journal 中要求名称不能以下划线或是数字开头。
		// 所以需要根据自己适配的 [los.Handler] 实现，注意该值是否会合规。
		K string

		V any
	}
)

func (l *Logger) NewRecord() *Record {
	e := recordPool.Get().(*Record)

	if e.Attrs != nil {
		e.Attrs = e.Attrs[:0]
	}
	e.Path = ""
	e.Line = 0
	e.AppendMessage = nil
	e.Created = time.Time{}
	e.logger = l
	e.isFree = false

	return e
}

func (l *Logger) With(k string, v any) *Record { return l.NewRecord().With(k, v) }

// depth 表示调用此方法的位置；
func (e *Record) initLocationCreated(depth int) {
	if e.Options().Location() {
		_, p, l, _ := runtime.Caller(depth + 2)
		e.Path = p
		e.Line = l
	}

	if e.Options().Created() {
		e.Created = time.Now() // 必须在当前方法中生成时间，NewRecord 可能相较 DepthXX() 方法的调用不在同一个时间段。
	}

	e.output()
}

// With 为当前记录添加属性
//
// 一旦内容输出，当前对象即被回收，再次调用当前方法是无效的。
func (e *Record) With(name string, val any) *Record {
	switch v := val.(type) {
	case localeutil.Stringer:
		e.Attrs = append(e.Attrs, Attr{K: name, V: v.LocaleString(e.logger.options.printer)})
	case AttrMarshaler:
		e.Attrs = append(e.Attrs, Attr{K: name, V: v.MarshalAttr()})
	default:
		e.Attrs = append(e.Attrs, Attr{K: name, V: v})
	}
	return e
}

func (e *Record) isEnable() bool { return e.logger.IsEnable() }

func (e *Record) Error(err error) { e.DepthError(1, err) }

func (e *Record) DepthError(depth int, err error) {
	if e.isFree {
		return
	} else if !e.isEnable() {
		e.free()
		return
	}

	if err == nil {
		panic("参数 err 不能为空")
	}

	switch ee := err.(type) {
	case xerrors.Formatter:
		e.AppendMessage = func(b *buffer.Buffer) { AppendError(e.logger.options.printer, b, ee) }
	case localeutil.Stringer:
		if pp := e.logger.options.printer; pp != nil {
			e.AppendMessage = func(b *buffer.Buffer) { b.AppendString(ee.LocaleString(pp)) }
		} else { // ee 必然是实现了 error 接口的
			e.AppendMessage = func(b *buffer.Buffer) { b.AppendString(err.Error()) }
		}
	default:
		e.AppendMessage = func(b *buffer.Buffer) { b.AppendString(err.Error()) }
	}

	e.initLocationCreated(depth)
}

func (e *Record) LocaleString(s localeutil.Stringer) { e.DepthLocaleString(1, s) }

func (e *Record) DepthLocaleString(depth int, s localeutil.Stringer) {
	if e.isEnable() && !e.isFree {
		e.AppendMessage = func(b *buffer.Buffer) { b.AppendString(s.LocaleString(e.logger.options.printer)) }
		e.initLocationCreated(depth)
	} else {
		e.free()
	}
}

// AppendError 将 ef 写入 b
func AppendError(p *localeutil.Printer, b *buffer.Buffer, ef xerrors.Formatter) {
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

func (e *Record) String(s string) { e.DepthString(1, s) }

func (e *Record) DepthString(depth int, s string) {
	if e.isEnable() && !e.isFree {
		e.AppendMessage = func(b *buffer.Buffer) { b.AppendString(s) }
		e.initLocationCreated(depth)
	} else {
		e.free()
	}
}

func (e *Record) Print(v ...any) { e.DepthPrint(1, v...) }

func (e *Record) DepthPrint(depth int, v ...any) {
	if e.isEnable() && !e.isFree {
		replaceLocaleString(e.logger.options.printer, v)
		e.AppendMessage = func(b *buffer.Buffer) { b.Append(v...) }
		e.initLocationCreated(depth)
	} else {
		e.free()
	}
}

func (e *Record) Printf(format string, v ...any) { e.DepthPrintf(1, format, v...) }

func (e *Record) DepthPrintf(depth int, format string, v ...any) {
	if e.isEnable() && !e.isFree {
		replaceLocaleString(e.logger.options.printer, v)
		e.AppendMessage = func(b *buffer.Buffer) { b.Appendf(format, v...) }
		e.initLocationCreated(depth)
	} else {
		e.free()
	}
}

func (e *Record) Buffer(f buffer.BufferFunc) { e.DepthBuffer(1, f) }

func (e *Record) DepthBuffer(depth int, f buffer.BufferFunc) {
	if e.isEnable() && !e.isFree {
		e.AppendMessage = f
		e.initLocationCreated(depth)
	} else {
		e.free()
	}
}

func (e *Record) output() {
	if err := e.logger.Handler().Handle(e); err != nil {
		e.logger.Options().errhandler(err)
	}
	e.free()
}

// Options 获取全局的配置项
func (e *Record) Options() *Options { return e.logger.Options() }

func (e *Record) free() {
	if !e.isFree && len(e.Attrs) < 32 {
		e.isFree = true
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
