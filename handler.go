// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"

	"github.com/issue9/term/v3/colors"

	"github.com/issue9/logs/v8/buffer"
)

// Handler 日志后端的处理接口
//
// 传递给 [New] 的 [Handler] 并不参与实际的内容输出，
// 只有由 [Handler.New] 构建的对象才会真正地参与内容输出。
// 所以像 [NewDispatchHandler] 这种本身的 Handle 不作为，
// 而由 New 返回的 [Handler.Handle] 有处理能力是可行的。
type Handler interface {
	// Handle 将 [Record] 写入日志
	//
	// [Record] 中各个字段的名称由处理器自行决定；
	// detail 表示是否显示错误的堆栈信息；
	//
	// NOTE: 此方法应该保证输出内容是以换行符作为结尾。
	Handle(r *Record)

	// New 根据当前对象的参数派生新的 [Handler] 对象
	//
	// detail 表示是否需要显示错误的调用堆栈信息；
	// lv 表示输出的日志级别；
	// attrs 表示日志属性；
	// 这三个参数主要供 [Handler] 缓存这些数据以提升性能；
	//
	// 对于重名的问题并无规定，只要 [Handler] 自身能处理相应的情况即可。
	//
	// NOTE: 即便所有的参数均为零值，也应该返回一个新的对象。
	New(detail bool, lv Level, attrs []Attr) Handler

	// Free 释放当前对象
	//
	// 实现者如果未作池化处理，可以是个空函数。但是操作必须是幂等的。
	Free()
}

////////////////////////////////// text

var textPool = &sync.Pool{New: func() any { return &textHandler{} }}

type textHandler struct {
	// textHandler 会被创建多个，所有实例的 w 共享一个 mux，所以 mux 和 w 一样是指针。
	w   io.Writer
	mux *sync.Mutex

	attrs  []byte // 预编译的属性值
	level  []byte // 预处理的 level 内容
	detail bool
	isFree bool
}

// NewTextHandler 返回将 [Record] 以普通文本的形式写入 w 的对象
//
// NOTE: 如果向 w 输出内容时出错，会将错误信息输出到终端作为最后的处理方式。
func NewTextHandler(w ...io.Writer) Handler {
	h := textPool.Get().(*textHandler)
	h.w = io.MultiWriter(w...)
	h.mux = &sync.Mutex{}
	h.attrs = h.attrs[:0]
	h.level = h.level[:0]
	h.detail = false
	h.isFree = false
	return h
}

func (h *textHandler) Handle(e *Record) {
	if err := h.handle(e); err != nil {
		fmt.Fprintf(os.Stderr, "NewTextHandler.Handle:%v\n", err)
	}
}

func (h *textHandler) Free() {
	if !h.isFree {
		h.isFree = true
		textPool.Put(h)
	}
}

func (h *textHandler) handle(e *Record) error {
	buf := buffer.New(h.detail)
	defer buf.Free()

	buf.AppendBytes(h.level...)

	var indent byte = ' '
	if e.AppendCreated != nil {
		buf.AppendBytes(' ').AppendFunc(e.AppendCreated)
		indent = '\t'
	}

	if e.AppendLocation != nil {
		buf.AppendBytes(' ').AppendFunc(e.AppendLocation)
		indent = '\t'
	}

	buf.AppendBytes(indent).AppendFunc(e.AppendMessage)

	buf.AppendBytes(h.attrs...)

	h.buildAttrs(buf, e.Attrs)

	buf.AppendBytes('\n')

	h.mux.Lock()
	defer h.mux.Unlock()
	// 必须要在 Buffer 回收之前将内容写入 h.w。一次性写入，性能更好一些。
	_, err := h.w.Write(buf.Bytes())
	return err
}

func (h *textHandler) New(detail bool, lv Level, attrs []Attr) Handler {
	buf := buffer.New(false)
	defer buf.Free()

	buf.AppendBytes(h.attrs...)
	h.buildAttrs(buf, attrs)

	hh := textPool.Get().(*textHandler)
	hh.w = h.w
	hh.mux = h.mux
	hh.attrs = slices.Clone(buf.Bytes())
	buf.Reset(false)
	hh.level = slices.Clone(buf.AppendBytes('[').AppendString(lv.String()).AppendBytes(']').Bytes())
	hh.detail = detail
	hh.isFree = false
	return hh
}

func (h *textHandler) buildAttrs(b *buffer.Buffer, attrs []Attr) {
	for _, p := range attrs {
		b.AppendBytes(' ').AppendString(p.K).AppendBytes('=')
		switch v := p.V.(type) {
		case string:
			b.AppendString(v)
		case int:
			b.AppendInt(int64(v), 10)
		case int64:
			b.AppendInt(v, 10)
		case int32:
			b.AppendInt(int64(v), 10)
		case int16:
			b.AppendInt(int64(v), 10)
		case int8:
			b.AppendInt(int64(v), 10)
		case uint:
			b.AppendUint(uint64(v), 10)
		case uint64:
			b.AppendUint(v, 10)
		case uint32:
			b.AppendUint(uint64(v), 10)
		case uint16:
			b.AppendUint(uint64(v), 10)
		case uint8:
			b.AppendUint(uint64(v), 10)
		case float32:
			b.AppendFloat(float64(v), 'f', -1, 32)
		case float64:
			b.AppendFloat(v, 'f', -1, 64)
		default:
			b.Append(p.V)
		}
	}
}

////////////////////////////////// json

var jsonPool = &sync.Pool{New: func() any { return &jsonHandler{} }}

type jsonHandler struct {
	w   io.Writer
	mux *sync.Mutex

	attrs  []byte // 与 Logger 关联的属性列表是已知的，可以预处理为文本内容。
	level  []byte // level 也是与 Logger 关联的，也可以预处理。
	detail bool
	isFree bool
}

// NewJSONHandler 返回将 [Record] 以 JSON 的形式写入 w 的对象
//
// NOTE: 如果向 w 输出内容时出错，会将错误信息输出到终端作为最后的处理方式。
func NewJSONHandler(w ...io.Writer) Handler {
	h := jsonPool.Get().(*jsonHandler)
	h.w = io.MultiWriter(w...)
	h.mux = &sync.Mutex{}
	h.attrs = h.attrs[:0]
	h.level = h.level[:0]
	h.detail = false
	h.isFree = false
	return h
}

func (h *jsonHandler) Free() {
	if !h.isFree {
		h.isFree = true
		jsonPool.Put(h)
	}
}

func (h *jsonHandler) Handle(e *Record) {
	b := buffer.New(h.detail)
	defer b.Free()

	b.AppendBytes('{')

	b.AppendBytes(h.level...)

	b.AppendString(`"message":`)

	tmp := buffer.New(b.Detail())
	e.AppendMessage(tmp)
	b.Modify(func(data []byte) []byte {
		data, _ = jsontext.AppendQuote(data, tmp.Bytes())
		return data
	})

	if e.AppendCreated != nil {
		b.AppendString(`,"created":`)
		tmp.Reset(b.Detail())
		e.AppendCreated(tmp)
		b.Modify(func(data []byte) []byte {
			data, _ = jsontext.AppendQuote(data, tmp.Bytes())
			return data
		})
	}

	if e.AppendLocation != nil {
		b.AppendString(`,"path":`)
		tmp.Reset(b.Detail())
		e.AppendLocation(tmp)
		b.Modify(func(data []byte) []byte {
			data, _ = jsontext.AppendQuote(data, tmp.Bytes())
			return data
		})
	}

	tmp.Free()

	if len(e.Attrs) > 0 || len(h.attrs) > 0 {
		b.AppendString(`,"attrs":[`)

		b.AppendBytes(h.attrs...)

		if len(e.Attrs) > 0 && len(h.attrs) > 0 {
			b.AppendBytes(',')
		}

		h.buildAttr(b, e.Attrs)

		b.AppendBytes(']')
	}

	b.AppendString("}\n") // 添加一个换行符，符合 [Handler.Handle] 的要求

	h.mux.Lock()
	defer h.mux.Unlock()
	if _, err := h.w.Write(b.Bytes()); err != nil {
		fmt.Fprintf(os.Stderr, "NewJSONHandler.Handle:%v\n", err)
	}
}

func (h *jsonHandler) New(detail bool, lv Level, attrs []Attr) Handler {
	buf := buffer.New(false)
	defer buf.Free()

	if len(h.attrs) > 0 {
		buf.AppendBytes(h.attrs...)
		if len(attrs) > 0 {
			buf.AppendBytes(',')
		}
	}
	h.buildAttr(buf, attrs)

	hh := jsonPool.Get().(*jsonHandler)
	hh.w = h.w
	hh.mux = h.mux
	hh.attrs = slices.Clone(buf.Bytes())
	buf.Reset(false)
	buf.AppendString(`"level":"`).AppendString(lv.String()).AppendString(`",`)
	hh.level = slices.Clone(buf.Bytes())
	hh.detail = detail
	hh.isFree = false
	return hh

}

func (h *jsonHandler) buildAttr(b *buffer.Buffer, attrs []Attr) {
	for i, p := range attrs {
		if i > 0 {
			b.AppendBytes(',')
		}
		b.AppendString(`{`)
		b.Modify(func(data []byte) []byte {
			data, _ = jsontext.AppendQuote(data, p.K)
			return data
		})
		b.AppendString(`:`)

		switch v := p.V.(type) {
		case string:
			b.Modify(func(data []byte) []byte {
				data, _ = jsontext.AppendQuote(data, v)
				return data
			})
		case error:
			b.Modify(func(data []byte) []byte {
				data, _ = jsontext.AppendQuote(data, v.Error())
				return data
			})
		case int:
			b.AppendInt(int64(v), 10)
		case int64:
			b.AppendInt(v, 10)
		case int32:
			b.AppendInt(int64(v), 10)
		case int16:
			b.AppendInt(int64(v), 10)
		case int8:
			b.AppendInt(int64(v), 10)
		case uint:
			b.AppendUint(uint64(v), 10)
		case uint64:
			b.AppendUint(v, 10)
		case uint32:
			b.AppendUint(uint64(v), 10)
		case uint16:
			b.AppendUint(uint64(v), 10)
		case uint8:
			b.AppendUint(uint64(v), 10)
		case float32:
			b.AppendFloat(float64(v), 'f', -1, 32)
		case float64:
			b.AppendFloat(v, 'f', -1, 64)
		default:
			val, err := json.Marshal(p.V)
			if err != nil {
				val = []byte(`"Err(` + err.Error() + `)"`)
			}
			b.AppendBytes(val...)
		}

		b.AppendBytes('}')
	}
}

////////////////////////////////// term

type termHandler struct {
	textHandler
	levels *[LevelFatal + 1][]byte // 将所有的颜色进行缓存
}

var termPool = &sync.Pool{New: func() any { return &termHandler{} }}

var defaultTermColors = map[Level]colors.Color{
	LevelInfo:  colors.Green,
	LevelDebug: colors.Yellow,
	LevelTrace: colors.Yellow,
	LevelWarn:  colors.Yellow,
	LevelError: colors.Red,
	LevelFatal: colors.Red,
}

// NewTermHandler 返回将 [Record] 写入终端的对象
//
// w 表示终端的接口，可以是 [os.Stderr] 或是 [os.Stdout]，
// 如果是其它的实现者则会带控制字符一起输出；
// foreColors 表示各类别信息的字符颜色，背景始终是默认色，未指定的颜色会从 [defaultTermColors] 获取；
//
// NOTE: 如果向 w 输出内容时出错，将会导致 panic。
func NewTermHandler(w io.Writer, foreColors map[Level]colors.Color) Handler {
	if w == nil {
		panic("参数 w 不能为空")
	}

	levels := &[LevelFatal + 1][]byte{}
	for l, cc := range defaultTermColors {
		if c, found := foreColors[l]; found {
			cc = c
		}
		levels[l] = []byte("[" + colors.Sprint(colors.Normal, cc, colors.Default, l.String()) + "]")
	}

	h := termPool.Get().(*termHandler)
	h.w = w
	h.mux = &sync.Mutex{}
	h.levels = levels
	h.attrs = h.attrs[:0]
	h.level = nil
	h.detail = false
	h.isFree = false
	return h
}

func (h *termHandler) Free() {
	if !h.isFree {
		h.isFree = true
		termPool.Put(h)
	}
}

func (h *termHandler) Handle(e *Record) {
	if err := h.handle(e); err != nil {
		// 大概率是写入终端失败，直接 panic。
		panic(fmt.Sprintf("NewTermHandler.Handle:%v\n", err))
	}
}

func (h *termHandler) New(detail bool, lv Level, attrs []Attr) Handler {
	if !IsValidLevel(lv) {
		panic("无效的参数 lv")
	}

	b := buffer.New(false)
	defer b.Free()
	h.buildAttrs(b, attrs)

	hh := termPool.Get().(*termHandler)
	hh.w = h.w
	hh.mux = h.mux
	hh.attrs = append(hh.attrs[:0], h.attrs...)
	hh.attrs = append(hh.attrs, b.Bytes()...)
	hh.level = (*h.levels)[lv]
	hh.detail = detail
	hh.levels = h.levels
	hh.isFree = false
	return hh
}

////////////////////////////////// dispatch

type dispatchHandler struct {
	handlers map[Level]Handler
}

// NewDispatchHandler 根据 [Level] 派发到不同的 [Handler] 对象
//
// 返回对象的 [Handler.New] 方法会根据其传递的 Level 参数从 d 中选择一个相应的对象返回。
func NewDispatchHandler(d map[Level]Handler) Handler {
	for lv := range levelStrings {
		if h, found := d[lv]; !found || h == nil {
			panic("NewDispatchHandler: 需指定所有 Level 对应的对象")
		}
	}

	return &dispatchHandler{handlers: d}
}

func (h *dispatchHandler) New(detail bool, lv Level, attrs []Attr) Handler {
	if hh, found := h.handlers[lv]; found {
		return hh.New(detail, lv, attrs)
	}
	panic(fmt.Sprintf("无效的 lv 参数：%v", lv)) // 由 [NewDispatchHandler] 确保不会执行到此
}

func (h *dispatchHandler) Handle(e *Record) { panic("不支持该功能") }
func (h *dispatchHandler) Free()            {}

////////////////////////////////// merge

type mergeHandler struct {
	handlers []Handler
}

// MergeHandler 将多个 [Handler] 合并成一个 [Handler] 接口对象
func MergeHandler(h ...Handler) Handler {
	handlers := make([]Handler, 0, len(h))
	for _, hh := range h {
		if h, ok := hh.(*mergeHandler); ok {
			handlers = append(handlers, h.handlers...)
		} else {
			handlers = append(handlers, hh)
		}
	}
	return &mergeHandler{handlers: handlers}
}

func (h *mergeHandler) Handle(e *Record) {
	for _, hh := range h.handlers {
		hh.Handle(e)
	}
}

func (h *mergeHandler) Free() {
	for _, hh := range h.handlers {
		hh.Free()
	}
}

func (h *mergeHandler) New(detail bool, lv Level, attrs []Attr) Handler {
	slices := make([]Handler, 0, len(h.handlers))
	for _, hh := range h.handlers {
		slices = append(slices, hh.New(detail, lv, attrs))
	}
	return MergeHandler(slices...)
}

////////////////////////////// nop

type nopHandler struct{}

var nop = &nopHandler{}

func NewNopHandler() Handler                          { return nop }
func (h *nopHandler) Handle(*Record)                  {}
func (h *nopHandler) Free()                           {}
func (h *nopHandler) New(bool, Level, []Attr) Handler { return h }
