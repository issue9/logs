// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"slices"
	"time"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/writers"
)

type jsonHandler struct {
	w     io.Writer               // 由 writers.Lock 包装，保证并发写入不交错；派生对象共享同一个 w。
	attrs map[*logs.Logger][]byte // 预编译的属性值
	level map[*logs.Logger][]byte // 预处理的 level 内容
}

// NewJSON 构建将日志以 JSON 格式写入 w 的 [logs.Handler] 实现
func NewJSON(w io.Writer) logs.Handler {
	return &jsonHandler{
		w:     writers.Lock(w),
		attrs: map[*logs.Logger][]byte{},
		level: map[*logs.Logger][]byte{},
	}
}

func (h *jsonHandler) Handle(e *logs.Record, l *logs.Logger) error {
	b := buffer.New(e.Options().Detail())
	defer b.Free()

	b.AppendBytes('{')

	b.AppendBytes(h.level[l]...)

	b.AppendString(`"message":`)

	tmp := buffer.New(b.Detail())
	e.AppendMessage(tmp)
	b.Modify(func(data []byte) []byte {
		data, _ = jsontext.AppendQuote(data, tmp.Bytes())
		return data
	})

	if e.Options().Created() {
		b.AppendString(`,"created":"`).AppendTime(e.Created, time.RFC3339).AppendBytes('"')
	}

	if e.Options().Location() {
		b.AppendString(`,"path":`)

		tmp.Reset(b.Detail())
		tmp.AppendString(e.Path).AppendBytes(':').AppendInt(int64(e.Line), 10)
		b.Modify(func(data []byte) []byte {
			data, _ = jsontext.AppendQuote(data, tmp.Bytes())
			return data
		})
	}

	tmp.Free()

	if len(e.Attrs) > 0 || len(h.attrs[l]) > 0 {
		b.AppendString(`,"attrs":[`)

		b.AppendBytes(h.attrs[l]...)

		if len(e.Attrs) > 0 && len(h.attrs[l]) > 0 {
			b.AppendBytes(',')
		}

		h.buildAttr(b, e.Attrs)

		b.AppendBytes(']')
	}

	b.AppendString("}\n") // 添加一个换行符，符合 [Handler.Handle] 的要求

	_, err := h.w.Write(b.Bytes())
	return err
}

func (h *jsonHandler) Prepare(l *logs.Logger, lv logs.Level, attrs []logs.Attr) {
	buf := buffer.New(false)
	defer buf.Free()

	h.buildAttr(buf, attrs)
	h.attrs[l] = slices.Clone(buf.Bytes())

	buf.Reset(false)
	buf.AppendString(`"level":"`).AppendString(lv.String()).AppendString(`",`)
	h.level[l] = slices.Clone(buf.Bytes())

}

func (h *jsonHandler) ReleasePrepare(l *logs.Logger) {
	delete(h.attrs, l)
	delete(h.level, l)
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
