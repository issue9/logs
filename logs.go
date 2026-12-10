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

// AttrMarshaler 定义了序列化日志属性的方法
//
// 属性值中如果实现了该接口，在序列化时会调用。
type AttrMarshaler interface {
	MarshalAttr() string
}

func map2Slice(p *localeutil.Printer, attrs map[string]any) []Attr {
	pairs := make([]Attr, 0, len(attrs))
	keys := slices.Collect(maps.Keys(attrs))
	slices.Sort(keys)

	if p == nil {
		for _, k := range keys {
			v := attrs[k]
			if vv, ok := v.(AttrMarshaler); ok {
				v = vv.MarshalAttr()
			}
			pairs = append(pairs, Attr{K: k, V: v})
		}
	} else {
		for _, k := range keys {
			v := attrs[k]
			switch vv := v.(type) {
			case localeutil.Stringer:
				v = vv.LocaleString(p)
			case AttrMarshaler:
				v = vv.MarshalAttr()
			}
			pairs = append(pairs, Attr{K: k, V: v})
		}
	}

	return pairs
}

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
	pattrs := h.Prepare(nil, attrs)
	for lv := range levelStrings {
		l.loggers[lv] = &Logger{
			level:        lv,
			logs:         l,
			attrs:        attrs,
			prepareAttrs: pattrs,
		}
	}

	return l
}

// New 声明一组带有 attrs 属性的日志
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
// 由 [New] 创建的根对象无法回收。回收之后的对象不应该再次使用。
func (logs *Logs) Free() {
	if logs.freeState == freeStateUsed {
		for _, l := range logs.loggers {
			if l != nil {
				l.free()
			}
		}
		clear(logs.loggers) // loggers 数量固定，用 clear 清除引用就行
		logs.freeState = freeStateFree
		logsPool.Put(logs)
	}
}

// Handler 返回关联的 [Handler] 对象
func (logs *Logs) Handler() Handler { return logs.Options().handler }
