// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !drawin

package syslog

import (
	"fmt"
	"sync"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

// Version syslog 日志的版本号
const Version = 1

type syslogHandler struct {
	o        *options
	severity Severity // 根 Handler 不参与输出，用 [SeverityUndefined] 作标记，同时用来判断是否为根对象。
	attrs    []logs.Attr

	freeOnce sync.Once
}

// New 提供支持 [RFC5424] 的 syslog
//
// [RFC5424]: https://www.rfc-editor.org/rfc/rfc5424
func New(o ...Option) logs.Handler {
	return &syslogHandler{
		o:        buildOptions(o...),
		severity: SeverityUndefined,
	}
}

func (h *syslogHandler) isRoot() bool { return h.severity == SeverityUndefined }

func (h *syslogHandler) Handle(e *logs.Record) error {
	// h.o / h.severity / h.attrs 在构造之后不再修改，可以在锁外构建报文。
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()
	h.buildMessage(buf, e)

	return h.o.conn.Write(buf.Bytes())
}

func (h *syslogHandler) New(lv logs.Level, attrs []logs.Attr) logs.Handler {
	p := GetSeverityByLevel(lv)
	if p == SeverityUndefined {
		panic(fmt.Sprintf("未找到 %v 对应的 syslog 类型", lv))
	}

	a := make([]logs.Attr, 0, len(h.attrs)+len(attrs))
	a = append(a, h.attrs...)
	a = append(a, attrs...)

	h.o.conn.New() // 添加计数

	return &syslogHandler{
		o:        h.o,
		severity: p,
		attrs:    a,
	}
}

func (h *syslogHandler) Free() {
	h.freeOnce.Do(func() {
		if !h.isRoot() {
			h.o.conn.Free()
		} else {
			h.o.conn.Close()
		}
	})
}
