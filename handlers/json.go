// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"slices"
	"strconv"
	"time"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/writers"
)

type jsonHandler struct {
	w      io.Writer                   // 由 writers.Lock 包装，保证并发写入不交错；派生对象共享同一个 w。
	levels [logs.LevelFatal + 1][]byte // 预处理的 level 内容
}

// NewJSON 构建将日志以 JSON 格式写入 w 的 [logs.Handler] 实现
func NewJSON(w io.Writer) logs.Handler {
	buf := buffer.New(false)
	defer buf.Free()
	levels := [logs.LevelFatal + 1][]byte{}
	for i := range logs.LevelFatal + 1 {
		levels[i] = slices.Clone(buf.AppendString(`"level":"`).AppendString(i.String()).AppendString(`",`).Bytes())
		buf.Reset(false)
	}

	return &jsonHandler{
		w:      writers.Lock(w),
		levels: levels,
	}
}

func (h *jsonHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	b := buffer.New(e.Options().Detail())
	defer b.Free()

	b.AppendBytes('{')

	b.AppendBytes(h.levels[e.Level()]...)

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

	if len(e.Attrs) > 0 || len(attrs) > 0 {
		b.AppendString(`,"attrs":[`)

		b.AppendBytes(attrs...)

		if len(e.Attrs) > 0 && len(attrs) > 0 {
			b.AppendBytes(',')
		}

		b.Modify(func(b []byte) []byte { return h.buildAttrs(b, e.Attrs) })

		b.AppendBytes(']')
	}

	b.AppendString("}\n") // 添加一个换行符，符合 [Handler.Handle] 的要求

	_, err := h.w.Write(b.Bytes())
	return err
}

func (h *jsonHandler) Prepare(dest []byte, attrs []logs.Attr) []byte {
	return h.buildAttrs(dest, attrs)
}

func (h *jsonHandler) buildAttrs(dest []byte, attrs []logs.Attr) []byte {
	for i, p := range attrs {
		if i > 0 {
			dest = append(dest, ',')
		}
		dest = append(dest, '{')
		dest, _ = jsontext.AppendQuote(dest, p.K)
		dest = append(dest, ':')

		switch v := p.V.(type) {
		case string:
			dest, _ = jsontext.AppendQuote(dest, v)
		case error:
			dest, _ = jsontext.AppendQuote(dest, v.Error())
		case int:
			dest = strconv.AppendInt(dest, int64(v), 10)
		case int64:
			dest = strconv.AppendInt(dest, v, 10)
		case int32:
			dest = strconv.AppendInt(dest, int64(v), 10)
		case int16:
			dest = strconv.AppendInt(dest, int64(v), 10)
		case int8:
			dest = strconv.AppendInt(dest, int64(v), 10)
		case uint:
			dest = strconv.AppendUint(dest, uint64(v), 10)
		case uint64:
			dest = strconv.AppendUint(dest, v, 10)
		case uint32:
			dest = strconv.AppendUint(dest, uint64(v), 10)
		case uint16:
			dest = strconv.AppendUint(dest, uint64(v), 10)
		case uint8:
			dest = strconv.AppendUint(dest, uint64(v), 10)
		case float32:
			dest = strconv.AppendFloat(dest, float64(v), 'f', -1, 32)
		case float64:
			dest = strconv.AppendFloat(dest, v, 'f', -1, 64)
		default:
			val, err := json.Marshal(p.V)
			if err != nil {
				val = []byte(`"Err(` + err.Error() + `)"`)
			}
			dest = append(dest, val...)
		}

		dest = append(dest, '}')
	}

	return dest
}
