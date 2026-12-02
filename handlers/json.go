// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"slices"
	"sync"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/writers"
)

var jsonPool = &sync.Pool{New: func() any { return &jsonHandler{} }}

type jsonHandler struct {
	w io.Writer // 由 writers.Lock 包装，保证并发写入不交错；派生对象共享同一个 w。

	attrs  []byte // 与 Logger 关联的属性列表是已知的，可以预处理为文本内容。
	level  []byte // level 也是与 Logger 关联的，也可以预处理。
	detail bool
	isFree bool
}

// NewJSON 返回将 [logs.Record] 以 JSON 的形式写入 w 的对象
//
// NOTE: 如果向 w 输出内容时出错，panic。
func NewJSON(w io.Writer) logs.Handler {
	h := jsonPool.Get().(*jsonHandler)
	h.w = writers.Lock(w)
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

func (h *jsonHandler) Handle(e *logs.Record) {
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

	if _, err := h.w.Write(b.Bytes()); err != nil {
		panic(fmt.Sprintf("NewJSONHandler.Handle:%v\n", err))
	}
}

func (h *jsonHandler) New(detail bool, lv logs.Level, attrs []logs.Attr) logs.Handler {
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
	hh.attrs = slices.Clone(buf.Bytes())
	buf.Reset(false)
	buf.AppendString(`"level":"`).AppendString(lv.String()).AppendString(`",`)
	hh.level = slices.Clone(buf.Bytes())
	hh.detail = detail
	hh.isFree = false
	return hh

}

func (h *jsonHandler) buildAttr(b *buffer.Buffer, attrs []logs.Attr) {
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
