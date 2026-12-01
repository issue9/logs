// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

//go:generate gomsgs extract -l=und -m -f=yaml -tag=comment -func=github.com/issue9/localeutil.Phrase,github.com/issue9/localeutil.Error,github.com/issue9/localeutil.StringPhrase ./
//go:generate gomsgs update -src=./locales/und.yaml -dest=./locales/zh.yaml

// Package logs 高性能的日志系统
package logs

import (
	"maps"
	"slices"
	"sync"

	"github.com/issue9/localeutil"
)

var logsPool = &sync.Pool{
	New: func() any {
		return &Logs{
			loggers: make([]*Logger, LevelFatal+1),
			attrs:   make([]Attr, 0, 1),
		}
	},
}

type freeState = int8

const (
	freeStateUsed = iota // 使用中
	freeStateRoot        // 根对象，无法回收
	freeStateFree        // 已回收，可再次使用
)

// Logs 日志对象
type Logs struct {
	// 当前对象的关联属性列表
	//
	// 如果当前对象不是根对象，则包含了除根对象以外的所有父对象属性以及自身添加的属性。
	// 以防止父对象被回收之后，无法找到父对象的 attrs 列表。
	attrs []Attr

	loggers   []*Logger
	options   *Options
	freeState freeState
}

// Marshaler 定义了序列化日志属性的方法
//
// [Record.With] 的 val 如果实现了该接口，那么在传递进去之后会调用该接口转换成字符串之后保存。
type Marshaler interface {
	MarshalLog() string
}

func map2Slice(p *localeutil.Printer, attrs map[string]any) []Attr {
	pairs := make([]Attr, 0, len(attrs))
	keys := slices.Collect(maps.Keys(attrs))
	slices.Sort(keys)

	if p == nil {
		for _, k := range keys {
			v := attrs[k]
			pairs = append(pairs, Attr{K: k, V: v})
		}
	} else {
		for _, k := range keys {
			v := attrs[k]
			if ls, ok := v.(localeutil.Stringer); ok {
				v = ls.LocaleString(p)
			}
			pairs = append(pairs, Attr{K: k, V: v})
		}
	}

	return pairs
}

// New 声明 [Logs] 对象
//
// h 如果为 nil，则表示采用 [NewNopHandler]。
func New(h Handler, o ...Option) *Logs {
	if h == nil {
		h = NewNopHandler()
	}

	l := &Logs{
		loggers:   make([]*Logger, LevelFatal+1),
		freeState: freeStateRoot,
	}

	oo := &Options{
		levels: levels2Uint8(AllLevels()),
		root:   l,
	}
	l.options = oo

	for _, opt := range o {
		opt(oo)
	}
	l.attrs = map2Slice(oo.printer, oo.rawAttrs)

	// 根对象为所有级别的日志创建实例
	for lv := range levelStrings {
		l.loggers[lv] = &Logger{
			options: oo,
			level:   lv,
			handler: h.New(oo.Detail(), lv, l.attrs),
		}
	}

	return l
}

// New 声明一组带有 attrs 属性的日志
func (logs *Logs) New(attrs map[string]any) *Logs {
	if logs.freeState == freeStateFree {
		panic("该对象已经被释放")
	}

	attrsSlice := map2Slice(logs.Options().printer, attrs)

	l := logsPool.Get().(*Logs)
	l.options = logs.options
	l.freeState = freeStateUsed
	// 根 Logs 的 loggers 是全部被初始化的。所以此处会让所有新声明的 Logs 也会被全部初始化。
	for key, ll := range logs.loggers {
		l.loggers[key] = ll.newFromSlice(attrsSlice)
	}

	l.attrs = l.attrs[:0]
	if logs.freeState != freeStateRoot {
		l.attrs = append(l.attrs, logs.attrs...)
	}
	l.attrs = append(l.attrs, attrsSlice...)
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
	logs.attrs = append(logs.attrs, attrsSlice...)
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
		clear(logs.attrs)   // 需要释放 Attr.V 的值
		clear(logs.loggers) // loggers 数量固定，用 clear 清除引用就行
		logs.freeState = freeStateFree
		logsPool.Put(logs)
	}
}
