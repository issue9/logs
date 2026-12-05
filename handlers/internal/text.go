// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package internal

import (
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

// AppendAttrsAsText 以 key=value 的形式将 attrs 追加到 b 中
func AppendAttrsAsText(b *buffer.Buffer, attrs []logs.Attr) {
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
