// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"io"
	"log"
	"sync"

	"github.com/issue9/localeutil"

	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/writers"
)

var loggerPool = &sync.Pool{New: func() any { return &Logger{} }}

// Logger 日志输出对象
type Logger struct {
	logs         *Logs
	level        Level
	attrs        []Attr
	prepareAttrs []byte
}

// IsEnable 当前日志是否会真实输出内容
func (l *Logger) IsEnable() bool { return l.Options().IsEnable(l.Level()) }

// Level 当前日志的类别
func (l *Logger) Level() Level { return l.level }

// AppendAttrs 添加新属性
//
// 不会影响之前调用 [Logger.New] 生成的对象。
//
// NOTE: 此方法不是并发安全的
func (l *Logger) AppendAttrs(attrs map[string]any) {
	l.appendAttrs(map2Slice(l.Options().printer, attrs))
}

func (l *Logger) appendAttrs(attrs []Attr) {
	l.attrs = append(l.attrs, attrs...)
	l.prepareAttrs = l.prepareAttrs[:0]

	var err error
	l.prepareAttrs, err = l.logs.handler().Prepare(l.prepareAttrs, l.attrs)
	if err != nil {
		l.Options().errHandler(err)
	}
}

// Error 将一条错误信息作为一条日志输出
//
// 这是 Print 的特化版本，在已知类型为 error 时，采用此方法会比 Print(err) 有更好的性能。
//
// 如果 err 实现了 [xerrors.FormatError] 接口，同时也会打印调用信息。
func (l *Logger) Error(err error) {
	if l.IsEnable() {
		l.NewRecord().DepthError(1, err)
	}
}

// DepthError 输出 error 类型的内容到日志
//
// 如果 [Options.HasLocation] 为 false，那么 depth 将不起实际作用。
func (l *Logger) DepthError(depth int, err error) {
	if l.IsEnable() {
		l.NewRecord().DepthError(depth+1, err)
	}
}

// String 将字符串作为一条日志输出
//
// 这是 Print 的特化版本，在已知类型为字符串时，采用此方法会比 Print(s) 有更好的性能。
func (l *Logger) String(s string) {
	if l.IsEnable() {
		l.NewRecord().DepthString(1, s)
	}
}

// DepthString 输出字符串类型的内容到日志
//
// 如果 [Options.HasLocation] 为 false，那么 depth 将不起实际作用。
func (l *Logger) DepthString(depth int, s string) {
	if l.IsEnable() {
		l.NewRecord().DepthString(depth+1, s)
	}
}

// LocaleString 输出一条本地化的信息
//
// 这是 Print 的特化版本，在已知类型为 [localeutil.Stringer] 时，采用此方法会比 Print(s) 有更好的性能。
func (l *Logger) LocaleString(s localeutil.Stringer) {
	if l.IsEnable() {
		l.NewRecord().DepthLocaleString(1, s)
	}
}

// DepthLocaleString 输出 [localeutil.Stringer]  类型的内容到日志
//
// depth 表示日志中显示的位置信息指向，如果是 0 表示调用当前函数的位置，
// 如果是 1 表示调用当前方法的上一级函数的位置，依次类推。
//
// 如果 [Options.HasLocation] 为 false，那么 depth 将不起实际作用。
func (l *Logger) DepthLocaleString(depth int, s localeutil.Stringer) {
	if l.IsEnable() {
		l.NewRecord().DepthLocaleString(depth+1, s)
	}
}

// Print 输出一条日志信息
func (l *Logger) Print(v ...any) {
	if l.IsEnable() {
		l.NewRecord().DepthPrint(1, v...)
	}
}

// DepthPrint 输出任意类型的内容到日志
//
// depth 表示日志中显示的位置信息指向，如果是 0 表示调用当前函数的位置，
// 如果是 1 表示调用当前方法的上一级函数的位置，依次类推。
//
// 如果 [Options.HasLocation] 为 false，那么 depth 将不起实际作用。
func (l *Logger) DepthPrint(depth int, v ...any) {
	if l.IsEnable() {
		l.NewRecord().DepthPrint(depth+1, v...)
	}
}

// Printf 输出一条日志信息
//
// NOTE: 不会对内容进行翻译，否则对于字符串类型的枚举类型可能会输出意想不到的内容，
// 如果需要翻译内容，可以调用 [Logger.LocaleString]。
func (l *Logger) Printf(format string, v ...any) {
	if l.IsEnable() {
		l.NewRecord().DepthPrintf(1, format, v...)
	}
}

// DepthPrintf 输出一段格式化的内容作为日志内容
//
// depth 表示日志中显示的位置信息指向，如果是 0 表示调用当前函数的位置，
// 如果是 1 表示调用当前方法的上一级函数的位置，依次类推。
//
// 如果 [Options.HasLocation] 为 false，那么 depth 将不起实际作用。
//
// NOTE: 不会对内容进行翻译，否则对于字符串类型的枚举类型可能会输出意想不到的内容，
// 如果需要翻译内容，可以调用 [Record.DepthLocaleString]。
func (l *Logger) DepthPrintf(depth int, format string, v ...any) {
	if l.IsEnable() {
		l.NewRecord().DepthPrintf(depth+1, format, v...)
	}
}

// Buffer 自定义输出
//
// 当需要输出一大段自定义的内容时，可以采用此方法。
func (l *Logger) Buffer(f buffer.BufferFunc) {
	if l.IsEnable() {
		l.NewRecord().DepthBuffer(1, f)
	}
}

func (l *Logger) DepthBuffer(depth int, f buffer.BufferFunc) {
	if l.IsEnable() {
		l.NewRecord().DepthBuffer(depth+1, f)
	}
}

// New 根据当前对象派生新的 [Logger]
//
// 新对象会继承当前对象原本的所有属性与参数指定的属性 attrs。
//
// NOTE: 此方法不是并发安全的
func (l *Logger) New(attrs map[string]any) *Logger {
	return l.newFromSlice(map2Slice(l.Options().printer, attrs))
}

func (l *Logger) newFromSlice(attrs []Attr) *Logger {
	ret := loggerPool.Get().(*Logger)
	ret.logs = l.logs
	ret.level = l.level
	ret.attrs = append(ret.attrs, l.attrs...)
	ret.attrs = append(ret.attrs, attrs...)

	var err error
	ret.prepareAttrs, err = ret.logs.handler().Prepare(ret.prepareAttrs, ret.attrs)
	if err != nil {
		l.Options().errHandler(err)
	}

	return ret
}

// LogLogger 将当前对象转换成标准库的日志对象
//
// [Handler.Handle] 要求输出的单条日志最起码在单独的一行之上，大部分的实现者可能就是插入一个换行符。
// 而 [log.Logger.Printf] 等方法也会自动加入一个换行符，从而导致尾部可能存在多个换行符。
// 所以此返回对象会在写放的最后一个字符是换行符的情况下删除最后一个字符。
// 但是如果用户是调用 [log.Logger.Write] 写入的内容并且最后个字符也是换行符，则换行符会被删除。
//
// NOTE: 不要设置返回对象的 Prefix 和 Flag，这些配置项与当前模块的功能有重叠。
// [log.Logger] 应该仅作为向 [Logger] 输入日志内容使用。
//
// BUG: 通过 [log.Logger.Write] 写入的最后一个字符是换行符则会被删除。
func (l *Logger) LogLogger() *log.Logger { return log.New(l.asWriter(), "", 0) }

// 仅供 [Logger.LogLogger] 使用，因为 depth 值的关系，只有固定的调用层级关系才能正常显示行号。
func (l *Logger) asWriter() io.Writer {
	return writers.WriteFunc(func(data []byte) (int, error) {
		n := len(data)
		if n > 0 && data[n-1] == '\n' {
			data = data[:len(data)-1] // log.Logger 会追加一个换行符，这里要去掉。
		}
		l.DepthString(4, string(data)) // DepthString 会检查 isEnabled
		return len(data), nil
	})
}

// 仅用于 [Logs] 对象中的生成的对象
func (l *Logger) free() {
	clear(l.attrs) // Attr.V 可以是任意类型，需要释放引用
	l.attrs = l.attrs[:0]
	l.prepareAttrs = l.prepareAttrs[:0]
	loggerPool.Put(l)
}
