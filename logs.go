// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

//go:generate gomsgs extract -l=und -m -f=yaml -tag=comment -func=github.com/issue9/localeutil.Phrase,github.com/issue9/localeutil.Error,github.com/issue9/localeutil.StringPhrase ./
//go:generate gomsgs update -src=./locales/und.yaml -dest=./locales/zh.yaml

// Package logs 高性能的日志系统
package logs

import (
	"log/slog"
	"maps"
	"slices"
	"sync"

	"github.com/issue9/localeutil"
)

var logsPool = &sync.Pool{
	New: func() any { return &Logs{loggers: make([]*Logger, LevelFatal+1)} },
}

type freeState = int8

const (
	freeStateUsed = iota // 使用中
	freeStateRoot        // 根对象，无法回收
	freeStateFree        // 已回收，可再次使用
)

// Logs 日志对象
type Logs struct {
	loggers   []*Logger
	options   *Options
	freeState freeState
}

func map2Slice(p *localeutil.Printer, attrs map[string]any) []Attr {
	pairs := make([]Attr, 0, len(attrs))
	keys := slices.Collect(maps.Keys(attrs))
	slices.Sort(keys)

	if p == nil {
		for _, k := range keys {
			pairs = append(pairs, Attr{K: k, V: attrs[k]})
		}
	} else {
		for _, k := range keys {
			v := attrs[k]
			switch vv := v.(type) {
			case localeutil.Stringer:
				v = vv.LocaleString(p)
			}
			pairs = append(pairs, Attr{K: k, V: v})
		}
	}

	return pairs
}

// New 创建 [Logs] 实例
//
// 如果 o 参数未指定 [WithLevels]，或是使用了空参数的 [WithLevels]，都表示禁用所有级别的日志。
//
// NOTE: 参数 h 由创建的 [Logs] 对象管理。即多个 New 方法不应该使用同一个 [Handler] 实例。
func New(h Handler, o ...Option) *Logs {
	if h == nil {
		panic("参数 h 不能为空")
	}

	oo := buildOptions(h, o...)
	l := &Logs{
		loggers:   make([]*Logger, LevelFatal+1),
		freeState: freeStateRoot,
		options:   oo,
	}

	if oo.slog {
		slog.SetDefault(slog.New(l.SLogHandler()))
	}

	// 根对象为所有级别的日志创建实例
	attrs := map2Slice(oo.printer, oo.rawAttrs)
	pattrs, err := h.Prepare(nil, attrs)
	if err != nil {
		oo.errHandler(err)
	}

	for lv := range levelStrings {
		l.loggers[lv] = &Logger{
			level:        lv,
			logs:         l,
			attrs:        slices.Clone(attrs), // logger 可能调用 AppendAttrs 添加数据
			prepareAttrs: slices.Clone(pattrs),
		}
	}

	return l
}

// New 声明一组带有 attrs 属性的日志
//
// NOTE: 此方法不是并发安全的
func (logs *Logs) New(attrs map[string]any) *Logs {
	if logs.freeState == freeStateFree {
		panic("当前对象已经被释放")
	}

	attrsSlice := map2Slice(logs.Options().printer, attrs)

	l := logsPool.Get().(*Logs)
	l.options = logs.options
	l.freeState = freeStateUsed
	// 根 Logs 的 loggers 是全部被初始化的。所以此处会让所有新声明的 Logs 也会被全部初始化。
	for key, ll := range logs.loggers {
		l.loggers[key] = ll.newFromSlice(attrsSlice)
	}

	return l
}

func (logs *Logs) INFO() *Logger { return logs.Logger(LevelInfo) }

func (logs *Logs) DEBUG() *Logger { return logs.Logger(LevelDebug) }

func (logs *Logs) TRACE() *Logger { return logs.Logger(LevelTrace) }

func (logs *Logs) WARN() *Logger { return logs.Logger(LevelWarn) }

func (logs *Logs) ERROR() *Logger { return logs.Logger(LevelError) }

func (logs *Logs) FATAL() *Logger { return logs.Logger(LevelFatal) }

// Logger 返回指定级别的日志对象
func (logs *Logs) Logger(lv Level) *Logger {
	if !IsValidLevel(lv) {
		panic("参数 lv 的值不是一个有效的值")
	}
	if logs.freeState == freeStateFree {
		panic("lv 指向的对象已经被回收")
	}

	return logs.loggers[lv]
}

// AppendAttrs 为所有的 [Logger] 对象添加属性
//
// NOTE: 此方法不是并发安全的
func (logs *Logs) AppendAttrs(attrs map[string]any) {
	if logs.freeState == freeStateFree {
		panic("当前对象已经回收")
	}

	attrsSlice := map2Slice(logs.Options().printer, attrs)

	for _, ll := range logs.loggers {
		if ll != nil {
			ll.appendAttrs(attrsSlice)
		}
	}
}

// Free 回收当前对象
//
// 如果是根对象(由 [New] 创建)，调用此方法会调用 [Handler.Free]。
// 且之后整个 [Logs] 及其派生的所有对象将不再可用。
//
// NOTE: 一旦调用此方法，那么由此方法生成的 [Logger] 对象也将一并回收，
// 比如 [Logs.INFO] 等方法创建的 [Logger] 会不再可用。
func (logs *Logs) Free() {
	switch logs.freeState {
	case freeStateUsed:
		for _, l := range logs.loggers {
			if l != nil {
				l.free()
			}
		}
		clear(logs.loggers) // loggers 数量固定，用 clear 清除引用就行
		logs.freeState = freeStateFree
		logs.options = nil
		logsPool.Put(logs)
	case freeStateRoot:
		logs.handler().Free()

		logs.loggers = nil
		logs.options = nil
		logs.freeState = freeStateFree
	}
}

func (logs *Logs) handler() Handler { return logs.Options().handler }
