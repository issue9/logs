// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"fmt"
	"maps"
	"os"

	"github.com/issue9/localeutil"
)

// 常用的日志时间格式
const (
	DateMilliLayout = "2006-01-02T15:04:05.000"
	DateMicroLayout = "2006-01-02T15:04:05.000000"
	DateNanoLayout  = "2006-01-02T15:04:05.000000000"

	MilliLayout = "15:04:05.000"
	MicroLayout = "15:04:05.000000"
	NanoLayout  = "15:04:05.000000000"
)

type ErrorHandler = func(error)

// Options 日志的全局设置对象
type Options struct {
	levels        uint8
	location      bool
	detail        bool
	createdFormat string
	printer       *localeutil.Printer
	rawAttrs      map[string]any
	slog          bool
	errhandler    ErrorHandler
}

type Option func(*Options)

func buildOptions(o ...Option) *Options {
	ret := &Options{}
	for _, opt := range o {
		opt(ret)
	}
	if ret.levels == 0 {
		ret.levels = levels2Uint8(AllLevels())
	}

	if ret.errhandler == nil {
		ret.errhandler = func(err error) {
			fmt.Fprint(os.Stderr, err.Error())
		}
	}

	return ret
}

// WithErrorHandler 指定错误处理方式
//
// 当 [Handler.Handle] 方法返回错误时，会调用此方法作最后的补救措施。
// 如果未指定此方法，则会直接输出到 [os.Stderr]。
func WithErrorHandler(eh ErrorHandler) Option { return func(o *Options) { o.errhandler = eh } }

// WithStd 是否接管标准库中 log 和 log/slog 中的全局输出函数
func WithStd(v bool) Option { return func(o *Options) { o.slog = v } }

// WithLevels 指定启用的日志级别
//
// 之后也可以通过 [Options.Enable] 进行修改。
func WithLevels(lv ...Level) Option { return func(o *Options) { o.levels = levels2Uint8(lv) } }

// WithLocale 指定本地化信息
//
// 如果为 nil，那么将禁用本地化输出，如果多次调用，则以最后一次为准。
//
// 设置了此值为影响以下几个方法中实现了 [localeutil.Stringer] 的参数：
//   - [Logger.Error] 和 [Record.Error] 中的 error 类型参数；
//   - Logger 和 Record 的 Print/Printf 中的 any 类型参数；
//   - [Record.With] 中的 any 类型参数
func WithLocale(p *localeutil.Printer) Option { return func(o *Options) { o.printer = p } }

// WithAttrs 为日志添加附加的固定属性字段
func WithAttrs(attrs map[string]any) Option {
	// NOTE: 无法确保 WithLocale 在 WithAttrs 之前调用，
	// 所以此处直接将 map 类型保存在 [Options]，而不是处理后的 slice。

	return func(o *Options) {
		if o.rawAttrs == nil {
			o.rawAttrs = maps.Clone(attrs)
			return
		}

		for k, v := range attrs {
			if _, found := o.rawAttrs[k]; found { // 可能多次调用 WithAttrs 造成重复元素
				panic(fmt.Sprintf("已经存在名称为 %s 的元素", k))
			}
			o.rawAttrs[k] = v
		}
	}
}

// WithDetail 错误信息的调用堆栈
//
// 如果向日志输出的是类型为 err 的信息，是否显示其调用堆栈。
//
// NOTE: 该设置仅对 [Logger.Error] 和 [Record.Error] 方法有效果，
// 如果将 err 传递给 [Logger.Printf] 和 [Record.Printf] 等方法，则遵照 [fmt.Appendf] 进行处理。
func WithDetail(v bool) Option { return func(l *Options) { l.detail = v } }

// WithCreated 指定日期的格式
//
// 如果 layout 为空将会禁用日期显示。
func WithCreated(layout string) Option { return func(o *Options) { o.createdFormat = layout } }

// WithLocation 是否显示定位信息
func WithLocation(v bool) Option { return func(o *Options) { o.location = v } }

// HasLocation 是否包含定位信息
func (o *Options) HasLocation() bool { return o.location }

// CreatedFormat created 的时间格式
//
// 如果返回空值，表示禁用在日志中显示时间信息。
func (o *Options) CreatedFormat() string { return o.createdFormat }

// SetLocation 设置是否输出位置信息
func (o *Options) SetLocation(v bool) { o.location = v }

// SetCreated 指定日期的格式
//
// 如果 v 为空将会禁用日期显示。
func (o *Options) SetCreated(v string) { o.createdFormat = v }

// SetLocale 改变本地化对象
func (o *Options) SetLocale(p *localeutil.Printer) { o.printer = p }

// SetDetail 是否显示错误的堆栈信息
func (o *Options) SetDetail(v bool) { o.detail = v }

func (o *Options) Detail() bool { return o.detail }

// Enable 允许的日志通道
//
// 调用此函数之后，所有不在 level 参数的通道都将被关闭。
func (o *Options) Enable(level ...Level) { o.levels = levels2Uint8(level) }

// IsEnable 指定级别日志是否会真实被启用
func (o *Options) IsEnable(l Level) bool {
	if !IsValidLevel(l) {
		return false
	}

	v := uint8(1) << l
	return o.levels&v == v
}

// Options 返回全局配置对象
func (logs *Logs) Options() *Options { return logs.options }

// Options 返回全局配置对象
func (l *Logger) Options() *Options { return l.options }
