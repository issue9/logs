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
	case TextAppender:
		bs = v.AppendText(bs, func(b []byte, a any) []byte { return appendText(b, a, timeLayout) })
	default:
		bs = fmt.Append(bs, val)
	}
	return bs
}
