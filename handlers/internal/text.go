// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package internal

import (
	"fmt"
	"strconv"
	"time"

	"github.com/issue9/logs/v8"
)

type TextAppender interface {
	// AppendText 将当前对象的内容序列化写入 dest 并返回
	//
	// appendVal 用于处理内部的类型转换
	AppendText(dest []byte, appendVal func([]byte, any) []byte) []byte
}

// AppendAttrsAsText 以 key=value 的形式将 attrs 追加到 b 中
func AppendAttrsAsText(bs []byte, attrs []logs.Attr, timeLayout string) []byte {
	for _, p := range attrs {
		bs = append(bs, ' ')
		bs = append(bs, p.K...)
		bs = append(bs, '=')
		bs = appendText(bs, p.V, timeLayout)
	}
	return bs
}

func appendText(bs []byte, val any, timeLayout string) []byte {
	switch v := val.(type) {
	case bool:
		bs = strconv.AppendBool(bs, v)
	case string:
		bs = append(bs, v...)
	case int:
		bs = strconv.AppendInt(bs, int64(v), 10)
	case int64:
		bs = strconv.AppendInt(bs, v, 10)
	case int32:
		bs = strconv.AppendInt(bs, int64(v), 10)
	case int16:
		bs = strconv.AppendInt(bs, int64(v), 10)
	case int8:
		bs = strconv.AppendInt(bs, int64(v), 10)
	case uint:
		bs = strconv.AppendUint(bs, uint64(v), 10)
	case uint64:
		bs = strconv.AppendUint(bs, v, 10)
	case uint32:
		bs = strconv.AppendUint(bs, uint64(v), 10)
	case uint16:
		bs = strconv.AppendUint(bs, uint64(v), 10)
	case uint8:
		bs = strconv.AppendUint(bs, uint64(v), 10)
	case float32:
		bs = strconv.AppendFloat(bs, float64(v), 'f', -1, 32)
	case float64:
		bs = strconv.AppendFloat(bs, float64(v), 'f', -1, 64)
	case time.Time:
		bs = v.AppendFormat(bs, timeLayout)
	case *time.Time:
		bs = v.AppendFormat(bs, timeLayout)
	case time.Duration:
		bs = append(bs, v.String()...)
	case *time.Duration:
		bs = append(bs, v.String()...)
	case []bool:
		bs = append(bs, '[')
		for idx, u := range v {
			if idx > 0 {
				bs = append(bs, ',')
			}
			bs = strconv.AppendBool(bs, u)
		}
		bs = append(bs, ']')
	case []int:
		bs = appendInts(bs, v)
	case []int8:
		bs = appendInts(bs, v)
	case []int16:
		bs = appendInts(bs, v)
	case []int32:
		bs = appendInts(bs, v)
	case []int64:
		bs = appendInts(bs, v)
	case []uint:
		bs = appendUints(bs, v)
	case []uint8:
		bs = appendUints(bs, v)
	case []uint16:
		bs = appendUints(bs, v)
	case []uint32:
		bs = appendUints(bs, v)
	case []uint64:
		bs = appendUints(bs, v)
	case []float32:
		bs = appendFloats(bs, v)
	case []float64:
		bs = appendFloats(bs, v)
	case []string:
		bs = append(bs, '[')
		for idx, u := range v {
			if idx > 0 {
				bs = append(bs, ',')
			}
			bs = append(bs, u...)
		}
		bs = append(bs, ']')
	case []time.Time:
		bs = append(bs, '[')
		for idx, u := range v {
			if idx > 0 {
				bs = append(bs, ',')
			}
			bs = append(bs, '"')
			bs = u.AppendFormat(bs, timeLayout)
			bs = append(bs, '"')
		}
		bs = append(bs, ']')
	case []*time.Time:
		bs = append(bs, '[')
		for idx, u := range v {
			if idx > 0 {
				bs = append(bs, ',')
			}
			bs = append(bs, '"')
			bs = u.AppendFormat(bs, timeLayout)
			bs = append(bs, '"')
		}
		bs = append(bs, ']')
	case []time.Duration:
		bs = append(bs, '[')
		for idx, u := range v {
			if idx > 0 {
				bs = append(bs, ',')
			}
			bs = append(bs, '"')
			bs = append(bs, u.String()...)
			bs = append(bs, '"')
		}
		bs = append(bs, ']')
	case []*time.Duration:
		bs = append(bs, '[')
		for idx, u := range v {
			if idx > 0 {
				bs = append(bs, ',')
			}
			bs = append(bs, '"')
			bs = append(bs, u.String()...)
			bs = append(bs, '"')
		}
		bs = append(bs, ']')
	case TextAppender:
		bs = v.AppendText(bs, func(b []byte, a any) []byte { return appendText(b, a, timeLayout) })
	default:
		bs = fmt.Append(bs, val)
	}
	return bs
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
		dest = strconv.AppendFloat(dest, float64(u), 'f', -1, 64)
	}
	return append(dest, ']')
}
