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

// JSONAppender 自定义 JSON 序列化需要实现的接口
type JSONAppender interface {
	// AppendJSON 将当前对象的内容序列化写入 dest 并返回
	//
	// appendVal 用于处理内部的类型转换
	AppendJSON(dest []byte, appendVal func([]byte, any) ([]byte, error)) ([]byte, error)
}

type jsonHandler struct {
	textHandler

	levelName   []byte
	messageName []byte
	createdName []byte
	pathName    []byte
	attrsName   []byte
}

type JSONOption func(*jsonHandler)

// WithJSONNameLevel 自定义 level 属性名
func WithJSONNameLevel(level string) JSONOption {
	return func(h *jsonHandler) { h.levelName = quote(level) }
}

// WithJSONNameMessage 自定义 message 属性名
func WithJSONNameMessage(msg string) JSONOption {
	return func(h *jsonHandler) { h.messageName = quote(msg) }
}

// WithJSONNameCreated 自定义 created 属性名
func WithJSONNameCreated(created string) JSONOption {
	return func(h *jsonHandler) { h.createdName = quote(created) }
}

// WithJSONNamePath 自定义 path 属性名
func WithJSONNamePath(path string) JSONOption {
	return func(h *jsonHandler) { h.pathName = quote(path) }
}

// WithJSONNameAttrs 自定义 attrs 属性名
func WithJSONNameAttrs(attrs string) JSONOption {
	return func(h *jsonHandler) { h.attrsName = quote(attrs) }
}

func quote(v string) []byte {
	name, err := jsontext.AppendQuote(nil, v)
	if err != nil {
		panic(err)
	}
	return append(name, ':')
}

// WithJSONTimeFormat 自定义时间的显示格式
//
// layout 时间的格式，不能包含双引号，否则会产生不正确的 JSON 格式。
func WithJSONTimeFormat(layout string) JSONOption {
	return func(h *jsonHandler) { h.timeLayout = layout }
}

// NewJSON 构建将日志以 JSON 格式写入 w 的 [logs.Handler] 实现
//
// 对于自定义类型，默认会使用 [json.Marshal] 进行编码，如果怕有性能问题，
// 可为自定义类型实现 [JSONAppender] 用以加强性能。
func NewJSON(w io.Writer, o ...JSONOption) logs.Handler {
	h := &jsonHandler{
		w:           writers.Lock(w),
		levelName:   []byte(`"level":`),
		messageName: []byte(`"message":`),
		createdName: []byte(`"created":`),
		pathName:    []byte(`"path":`),
		attrsName:   []byte(`"attrs":`),
		timeLayout:  time.RFC3339,
	}

	for _, opt := range o {
		opt(h)
	}

	buf := buffer.New(false)
	defer buf.Free()
	for i := range logs.LevelFatal + 1 {
		buf.AppendBytes(h.levelName...).AppendBytes('"').AppendString(i.String()).AppendString(`",`)
		h.levels[i] = slices.Clone(buf.Bytes())
		buf.Reset(false)
	}
	h.levelName = nil // 该值在构造函数之后即无用了

	return h
}

func (h *jsonHandler) Handle(e *logs.Record, attrs []byte, rattrs []logs.Attr) error {
	b := buffer.New(e.Options().Detail())
	defer b.Free()

	b.AppendBytes('{')

	b.AppendBytes(h.levels[e.Level()]...)

	b.AppendBytes(h.messageName...)

	tmp := buffer.New(b.Detail())
	defer tmp.Free()
	var err error

	e.AppendMessage(tmp)
	b.Modify(func(data []byte) []byte {
		data, err = jsontext.AppendQuote(data, tmp.Bytes())
		return data
	})
	if err != nil {
		return err
	}

	if e.Options().Created() {
		b.AppendBytes(',').AppendBytes(h.createdName...).AppendBytes('"').AppendTime(e.Created, h.timeLayout).AppendBytes('"')
	}

	if e.Options().Location() {
		b.AppendBytes(',').AppendBytes(h.pathName...)

		tmp.Reset(b.Detail())
		tmp.AppendString(e.Path).AppendBytes(':').AppendInt(int64(e.Line), 10)

		b.Modify(func(data []byte) []byte {
			data, err = jsontext.AppendQuote(data, tmp.Bytes())
			return data
		})
		if err != nil {
			return err
		}
	}

	if len(e.Attrs) > 0 || len(attrs) > 0 {
		b.AppendBytes(',').AppendBytes(h.attrsName...).AppendBytes('[')

		b.AppendBytes(attrs...)

		if len(e.Attrs) > 0 && len(attrs) > 0 {
			b.AppendBytes(',')
		}

		b.Modify(func(b []byte) []byte {
			b, err = h.buildAttrs(b, e.Attrs)
			return b
		})
		if err != nil {
			return err
		}

		b.AppendBytes(']')
	}

	b.AppendString("}\n") // 添加一个换行符，符合 [Handler.Handle] 的要求

	_, err = h.w.Write(b.Bytes())
	return err
}

func (h *jsonHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	return h.buildAttrs(dest, attrs)
}

func (h *jsonHandler) buildAttrs(dest []byte, attrs []logs.Attr) (bs []byte, err error) {
	for i, p := range attrs {
		if i > 0 {
			dest = append(dest, ',')
		}
		dest = append(dest, '{')
		if dest, err = jsontext.AppendQuote(dest, p.K); err != nil {
			return dest, err
		}
		dest = append(dest, ':')

		if dest, err = h.appendValue(dest, p.V); err != nil {
			return dest, err
		}

		dest = append(dest, '}')
	}

	return dest, nil
}

func (h *jsonHandler) appendValue(dest []byte, val any) (bs []byte, err error) {
	if val == nil {
		return append(dest, []byte("null")...), nil
	}

	switch v := val.(type) {
	case string:
		if dest, err = jsontext.AppendQuote(dest, v); err != nil {
			return dest, err
		}
	case error:
		if dest, err = jsontext.AppendQuote(dest, v.Error()); err != nil {
			return dest, err
		}
	case bool:
		dest = strconv.AppendBool(dest, v)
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
		dest = jsontext.AppendFloat(dest, float64(v), 32)
	case float64:
		dest = jsontext.AppendFloat(dest, float64(v), 64)
	case time.Time:
		dest = append(dest, '"')
		dest = v.AppendFormat(dest, h.timeLayout)
		dest = append(dest, '"')
	case *time.Time:
		dest = append(dest, '"')
		dest = v.AppendFormat(dest, h.timeLayout)
		dest = append(dest, '"')
	case time.Duration:
		dest = append(dest, '"')
		dest = append(dest, v.String()...)
		dest = append(dest, '"')
	case *time.Duration:
		dest = append(dest, '"')
		dest = append(dest, v.String()...)
		dest = append(dest, '"')
	case []bool:
		dest = append(dest, '[')
		for idx, u := range v {
			if idx > 0 {
				dest = append(dest, ',')
			}
			dest = strconv.AppendBool(dest, u)
		}
		dest = append(dest, ']')
	case []int:
		dest = appendInts(dest, v)
	case []int8:
		dest = appendInts(dest, v)
	case []int16:
		dest = appendInts(dest, v)
	case []int32:
		dest = appendInts(dest, v)
	case []int64:
		dest = appendInts(dest, v)
	case []uint:
		dest = appendUints(dest, v)
	case []uint8:
		dest = appendUints(dest, v)
	case []uint16:
		dest = appendUints(dest, v)
	case []uint32:
		dest = appendUints(dest, v)
	case []uint64:
		dest = appendUints(dest, v)
	case []float32:
		dest = appendFloats(dest, v)
	case []float64:
		dest = appendFloats(dest, v)
	case []string:
		dest = append(dest, '[')
		for idx, u := range v {
			if idx > 0 {
				dest = append(dest, ',')
			}
			if dest, err = jsontext.AppendQuote(dest, u); err != nil {
				return dest, err
			}
		}
		dest = append(dest, ']')
	case []time.Time:
		dest = append(dest, '[')
		for idx, u := range v {
			if idx > 0 {
				dest = append(dest, ',')
			}
			dest = append(dest, '"')
			dest = u.AppendFormat(dest, h.timeLayout)
			dest = append(dest, '"')
		}
		dest = append(dest, ']')
	case []*time.Time:
		dest = append(dest, '[')
		for idx, u := range v {
			if idx > 0 {
				dest = append(dest, ',')
			}
			dest = append(dest, '"')
			dest = u.AppendFormat(dest, h.timeLayout)
			dest = append(dest, '"')
		}
		dest = append(dest, ']')
	case []time.Duration:
		dest = append(dest, '[')
		for idx, u := range v {
			if idx > 0 {
				dest = append(dest, ',')
			}
			dest = append(dest, '"')
			dest = append(dest, u.String()...)
			dest = append(dest, '"')
		}
		dest = append(dest, ']')
	case []*time.Duration:
		dest = append(dest, '[')
		for idx, u := range v {
			if idx > 0 {
				dest = append(dest, ',')
			}
			dest = append(dest, '"')
			dest = append(dest, u.String()...)
			dest = append(dest, '"')
		}
		dest = append(dest, ']')
	case JSONAppender:
		if dest, err = v.AppendJSON(dest, h.appendValue); err != nil {
			return dest, err
		}
	default:
		val, err := json.Marshal(v)
		if err != nil {
			return dest, err
		}
		dest = append(dest, val...)
	}

	return dest, nil
}

func appendInts[T int | int8 | int16 | int32 | int64](dest []byte, s []T) []byte {
	dest = append(dest, '[')
	for idx, u := range s {
		if idx > 0 {
			dest = append(dest, ',')
		}
		dest = strconv.AppendInt(dest, int64(u), 10)
	}
	return append(dest, ']')
}

func appendUints[T uint | uint8 | uint16 | uint32 | uint64](dest []byte, s []T) []byte {
	dest = append(dest, '[')
	for idx, u := range s {
		if idx > 0 {
			dest = append(dest, ',')
		}
		dest = strconv.AppendUint(dest, uint64(u), 10)
	}
	return append(dest, ']')
}

func appendFloats[T float32 | float64](dest []byte, s []T) []byte {
	dest = append(dest, '[')
	for idx, u := range s {
		if idx > 0 {
			dest = append(dest, ',')
		}
		dest = jsontext.AppendFloat(dest, float64(u), 64)
	}
	return append(dest, ']')
}
