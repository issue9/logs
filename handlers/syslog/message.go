// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

package syslog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/issue9/conv"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

func (h *syslogHandler) buildMessage(buf *buffer.Buffer, e *logs.Record, attrs []byte, rattrs []logs.Attr) {
	// <PRI>VERSION SP TIMESTAMP SP HOSTNAME SP APP-NAME SP PROCID SP MSGID SP STRUCTURED-DATA SP MSG
	buf.AppendBytes('<').AppendInt(int64(calcPriority(GetSeverityByLevel(e.Level()), h.o.facility)), 10).AppendBytes('>')
	buf.AppendInt(int64(Version), 10).AppendBytes(' ')

	if e.Options().Created() {
		buf.AppendTime(e.Created, time.RFC3339)
	} else {
		buf.AppendBytes('-')
	}
	buf.AppendBytes(' ')

	appendField(buf, h.o.hostname)
	buf.AppendBytes(' ')
	appendField(buf, h.o.appName)
	buf.AppendBytes(' ')

	// PROCID 和 MSGID 从同名属性中取值，找不到时输出 NILVALUE。
	appendField(buf, findAttr(rattrs, e.Attrs, h.o.procIDName))
	buf.AppendBytes(' ')
	appendField(buf, findAttr(rattrs, e.Attrs, h.o.msgIDName))
	buf.AppendBytes(' ')

	appendSD(buf, h.o.sdid, attrs, e.Attrs)
	buf.AppendBytes(' ')

	e.AppendMessage(buf)

	if h.o.octetCounted {
		// MSG-LEN SP SYSLOG-MSG，接收方按长度定界，不能再追加 LF trailer。
		prependOctetCount(buf)
	}
}

// findAttr 从后往前查找指定名称的值作为 PROCID/MSGID
func findAttr(attrs1, attrs2 []logs.Attr, name string) string {
	if name == "" {
		return ""
	}

	for _, attr := range slices.Backward(attrs2) {
		if attr.K == name {
			if attr.V == nil {
				return ""
			}
			return fmt.Sprint(attr.V)
		}
	}

	for _, attr := range slices.Backward(attrs1) {
		if attr.K == name {
			if attr.V == nil {
				return ""
			}
			return fmt.Sprint(attr.V)
		}
	}

	return ""
}

// appendSD 将 attrs 作为 STRUCTURED-DATA 中的 attrs 元素输出
func appendSD(buf *buffer.Buffer, sdid string, attrs []byte, attrs2 []logs.Attr) {
	if len(attrs) == 0 && len(attrs2) == 0 {
		buf.AppendBytes('-')
		return
	}

	buf.AppendBytes('[').AppendString(sdid)

	if len(attrs) > 0 {
		buf.AppendBytes(attrs...)
	}

	for _, attr := range attrs2 {
		buf.Modify(func(b []byte) []byte {
			return appendSDKV(b, attr)
		})
	}

	buf.AppendBytes(']')
}

// 插入的属性带前置空格，没有后置空格
func appendSDKV(dest []byte, attr logs.Attr) []byte {
	dest = append(dest, ' ')
	dest = append(dest, attr.K...)
	dest = append(dest, '=', '"')
	dest = append(dest, escapeSDReplacer.Replace(conv.MustString(attr.V, ""))...)
	return append(dest, '"')
}

// 转义 SD-PARAM 值中的特殊字符：'\'、'"' 和 ']'。
var escapeSDReplacer = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `]`, `\]`)

// prependOctetCount 在 buf 前添加 MSG-LEN SP
//
// MSG-LEN 是 SYSLOG-MSG 的字节数，不包含前缀自身。
func prependOctetCount(buf *buffer.Buffer) {
	// 21 是 MSG-LEN SP 的最大长度。64 位平台上 int 最长 19 位，再加一个空格，21 足够容纳所有情况。
	var prefixBuf [21]byte
	prefix := strconv.AppendInt(prefixBuf[:0], int64(buf.Len()), 10)
	prefix = append(prefix, ' ')

	buf.Modify(func(b []byte) []byte {
		b = append(b, prefix...)
		copy(b[len(prefix):], b[:len(b)-len(prefix)]) // 将原来 b 的内容向后移动 len(prefix) 个位位置
		copy(b, prefix)
		return b
	})
}

// appendField 输出 HOSTNAME、APP-NAME 等字段，空值输出 NILVALUE('-')
func appendField(buf *buffer.Buffer, s string) {
	if s == "" {
		buf.AppendBytes('-')
		return
	}
	buf.AppendString(s)
}
