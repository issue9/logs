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

	levelName   []byte
	messageName []byte
	createdName []byte
	pathName    []byte
	attrsName   []byte
	timeFormat  string
}

type JSONOption func(*jsonHandler)

// WithJSONNames 自定义字段的名称
//
// [logs.Record] 的相关字段会指定以下的默认值：
//   - 日志级别 level
//   - 日志内容 message
//   - 触发日志所在的位置 path
//   - 触发日志的时间 created
//   - 日志属性 attrs
//
// 此方法可以修改这些默认值
func WithJSONNames(level, msg, created, path, attrs string) JSONOption {
	quote := func(v string) []byte {
		name, err := jsontext.AppendQuote(nil, v)
		if err != nil {
			panic(err)
		}
		return append(name, ':')
	}

	return func(h *jsonHandler) {
		if level != "" {
			h.levelName = quote(level)
		}

		if msg != "" {
			h.messageName = quote(msg)
		}

		if created != "" {
			h.createdName = quote(created)
		}

		if path != "" {
			h.pathName = quote(path)
		}

		if attrs != "" {
			h.attrsName = quote(attrs)
		}
	}
}

// WithJSONTimeFormat 自定义时间的显示格式
func WithJSONTimeFormat(layout string) JSONOption {
	return func(h *jsonHandler) { h.timeFormat = layout }
}

// NewJSON 构建将日志以 JSON 格式写入 w 的 [logs.Handler] 实现
func NewJSON(w io.Writer, o ...JSONOption) logs.Handler {
	opt := &jsonHandler{
		levelName:   []byte(`"level":`),
		messageName: []byte(`"message":`),
		createdName: []byte(`"created":`),
		pathName:    []byte(`"path":`),
		attrsName:   []byte(`"attrs":`),
		timeFormat:  time.RFC3339,
	}

	for _, oo := range o {
		oo(opt)
	}

	buf := buffer.New(false)
	defer buf.Free()
	levels := [logs.LevelFatal + 1][]byte{}
	for i := range logs.LevelFatal + 1 {
		buf.AppendBytes(opt.levelName...).AppendBytes('"').AppendString(i.String()).AppendString(`",`)
		levels[i] = slices.Clone(buf.Bytes())
		buf.Reset(false)
	}

	opt.w = writers.Lock(w)
	opt.levels = levels
	return opt
}

func (h *jsonHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	b := buffer.New(e.Options().Detail())
	defer b.Free()

	b.AppendBytes('{')

	b.AppendBytes(h.levels[e.Level()]...)

	b.AppendBytes(h.messageName...)

	tmp := buffer.New(b.Detail())
	e.AppendMessage(tmp)
	b.Modify(func(data []byte) []byte {
		data, _ = jsontext.AppendQuote(data, tmp.Bytes())
		return data
	})

	if e.Options().Created() {
		b.AppendBytes(',').AppendBytes(h.createdName...).AppendBytes('"').AppendTime(e.Created, h.timeFormat).AppendBytes('"')
	}

	if e.Options().Location() {
		b.AppendBytes(',').AppendBytes(h.pathName...)

		tmp.Reset(b.Detail())
		tmp.AppendString(e.Path).AppendBytes(':').AppendInt(int64(e.Line), 10)
		b.Modify(func(data []byte) []byte {
			data, _ = jsontext.AppendQuote(data, tmp.Bytes())
			return data
		})
	}

	tmp.Free()

	if len(e.Attrs) > 0 || len(attrs) > 0 {
		b.AppendBytes(',').AppendBytes(h.attrsName...).AppendBytes('[')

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
		case time.Time:
			dest = append(dest, '"')
			dest = v.AppendFormat(dest, h.timeFormat)
			dest = append(dest, '"')
		case *time.Time:
			dest = append(dest, '"')
			dest = v.AppendFormat(dest, h.timeFormat)
			dest = append(dest, '"')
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
