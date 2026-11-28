// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"io"
	"log"
	"sync"

	"github.com/issue9/localeutil"

	"github.com/issue9/logs/v7/writers"
)

var (
	loggerPool     = &sync.Pool{New: func() any { return &Logger{} }}
	withRecordPool = &sync.Pool{New: func() any { return &withOutput{} }}
	disabledOutput = &disableOutput{}
)

type (
	// Output 定义了输出一条日志的各种方法
	//
	// 这可能是一个临时对象，当调用除 With 之外的方法输出日志之后，
	// 将不再保证对象依然是有效的。
	Output interface {
		// With 为输出的日志带上指定的参数
		//
		// 返回对象与当前对象未必是同一个，由实现者决定。
		// 且返回对象是一次性的，在调用 Error、String 等输出之后即被回收。
		//
		// 如果 val 实现了 [localeutil.Stringer] 或是 [Marshaler] 接口，
		// 将被转换成字符串保存。
		With(name string, val any) Output

		// Error 将一条错误信息作为一条日志输出
		//
		// 这是 Print 的特化版本，在已知类型为 error 时，
		// 采用此方法会比 Print(err) 有更好的性能。
		//
		// 如果 err 实现了 [xerrors.FormatError] 接口，同时也会打印调用信息。
		Error(err error)

		// LocaleString 输出一条本地化的信息
		//
		// 这是 Print 的特化版本，在已知类型为 [localeutil.Stringer] 时，
		// 采用此方法会比 Print(s) 有更好的性能。
		LocaleString(localeutil.Stringer)

		// String 将字符串作为一条日志输出
		//
		// 这是 Print 的特化版本，在已知类型为字符串时，
		// 采用此方法会比 Print(s) 有更好的性能。
		String(s string)

		// Print 输出一条日志信息
		Print(v ...any)

		// Printf 输出一条日志信息
		//
		// NOTE: 不会对内容进行翻译，否则对于字符串类型的枚举类型可能会输出意想不到的内容，
		// 如果需要翻译内容，可以调用 [Output.LocaleString]。
		Printf(format string, v ...any)

		// Buffer 自定义输出
		//
		// 当需要输出一大段自定义的内容时，可以采用此方法。
		Buffer(BufferFunc)
	}

	// Logger 日志输出对象
	//
	// 这是 [Output] 接口的实现。
	Logger struct {
		lv   Level
		logs *Logs
		h    Handler
	}

	withOutput struct {
		l *Logger
		r *Record
	}

	disableOutput struct{}
)

// IsEnable 当前日志是否会真实输出内容
//
// 此返回值与 [Logs.IsEnable] 返回的值是相同的。
func (l *Logger) IsEnable() bool { return l.logs.IsEnable(l.Level()) }

// Level 当前日志的类别
func (l *Logger) Level() Level { return l.lv }

// AppendAttrs 添加新属性
//
// 不会影响之前调用 [Logger.New] 生成的对象。
func (l *Logger) AppendAttrs(attrs map[string]any) {
	l.h = l.h.New(l.logs.detail, l.Level(), map2Slice(l.logs.printer, attrs))
}

// With 创建 [Output] 对象
func (l *Logger) With(name string, val any) Output {
	if !l.IsEnable() {
		return disabledOutput
	}

	r := withRecordPool.Get().(*withOutput)
	r.l = l
	r.r = l.logs.NewRecord().with(name, val)
	return r
}

func (l *Logger) Error(err error) {
	if l.IsEnable() {
		l.logs.NewRecord().DepthError(3, err).Output(l)
	}
}

func (l *Logger) String(s string) {
	if l.IsEnable() {
		l.logs.NewRecord().DepthString(3, s).Output(l)
	}
}

func (l *Logger) LocaleString(s localeutil.Stringer) {
	if l.IsEnable() {
		l.logs.NewRecord().DepthLocaleString(3, s).Output(l)
	}
}

func (l *Logger) Print(v ...any) {
	if l.IsEnable() {
		l.logs.NewRecord().DepthPrint(3, v...).Output(l)
	}
}

func (l *Logger) Printf(format string, v ...any) {
	if l.IsEnable() {
		l.logs.NewRecord().DepthPrintf(3, format, v...).Output(l)
	}
}

func (l *Logger) Buffer(f BufferFunc) {
	if l.IsEnable() {
		l.logs.NewRecord().DepthBuffer(3, f).Output(l)
	}
}

// New 根据当前对象派生新的 [Logger]
//
// 新对象会继承当前对象的 [Logger.attrs] 同时还拥有参数 attrs。
func (l *Logger) New(attrs map[string]any) *Logger {
	ll := loggerPool.Get().(*Logger)
	ll.lv = l.lv
	ll.logs = l.logs
	ll.h = l.Handler().New(l.logs.detail, l.Level(), map2Slice(l.logs.printer, attrs))
	return ll
}

// LogLogger 将当前对象转换成标准库的日志对象
//
// NOTE: 不要设置返回对象的 Prefix 和 Flag，这些配置项与当前模块的功能有重叠。
// [log.Logger] 应该仅作为向 [Logger] 输入 [Record.Message] 内容使用。
func (l *Logger) LogLogger() *log.Logger {
	w := io.Discard
	if l.IsEnable() {
		w = l.asWriter()
	}
	return log.New(w, "", 0)
}

// 仅供 [Logger.LogLogger] 使用，因为 depth 值的关系，只有固定的调用层级关系才能正常显示行号。
func (l *Logger) asWriter() io.Writer {
	return writers.WriteFunc(func(data []byte) (int, error) {
		l.logs.NewRecord().DepthString(6, string(data)).Output(l)
		return len(data), nil
	})
}

// Handler 返回关联的 [Handler] 对象
func (l *Logger) Handler() Handler { return l.h }

// 仅用于 [AttrLogs] 对象中的生成的对象
func (l *Logger) free() { loggerPool.Put(l) }

func (e *withOutput) With(name string, val any) Output {
	e.r.with(name, val)
	return e
}

func (e *withOutput) Error(err error) {
	e.r.DepthError(3, err).Output(e.l)
	e.free()
}

func (e *withOutput) String(s string) {
	e.r.DepthString(3, s).Output(e.l)
	e.free()
}

func (e *withOutput) LocaleString(s localeutil.Stringer) {
	e.r.DepthLocaleString(3, s).Output(e.l)
	e.free()
}

func (e *withOutput) Print(v ...any) {
	e.r.DepthPrint(3, v...).Output(e.l)
	e.free()
}

func (e *withOutput) Printf(format string, v ...any) {
	e.r.DepthPrintf(3, format, v...).Output(e.l)
	e.free()
}

func (e *withOutput) Buffer(f BufferFunc) {
	e.r.DepthBuffer(3, f)
	e.free()
}

func (e *withOutput) free() { withRecordPool.Put(e) }

func (l *disableOutput) With(string, any) Output { return l }

func (l *disableOutput) Error(error) {}

func (l *disableOutput) String(string) {}

func (l *disableOutput) LocaleString(localeutil.Stringer) {}

func (l *disableOutput) Print(...any) {}

func (l *disableOutput) Printf(string, ...any) {}

func (l *disableOutput) Buffer(f BufferFunc) {}
