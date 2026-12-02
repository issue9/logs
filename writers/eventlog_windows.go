// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package writers

import (
	"io"

	"golang.org/x/sys/windows/svc/eventlog"
)

const (
	EventLogInfo    = eventlog.Info
	EventLogWarning = eventlog.Warning
	EventLogError   = eventlog.Error

	defaultEventID = uint32(0x4000_0001)
)

type eventlogWriter struct {
	el     *eventlog.Log
	typ    int
	eid    uint32
	closed bool
}

// NewEventLog 返回写入 eventlog 的接口
//
// t 表示以哪个类型写入 eventlog，可以以或的方式组合，比如 EventLogError | EventLogInfo；
// 如果 host 不为空，则会使用 [eventlog.OpenRemote] 打开 EventLog 否则使用 [Eventlog.Open]。
// eid 如果为 0，则会使用 0x4000_0001 代替。
func NewEventLog(t int, eid uint32, source, host string) (w io.WriteCloser, err error) {
	var el *eventlog.Log
	if eid == 0 {
		eid = defaultEventID
	}

	if host != "" {
		el, err = eventlog.OpenRemote(host, source)
	} else {
		el, err = eventlog.Open(source)
	}
	if err != nil {
		return nil, err
	}

	return &eventlogWriter{
		typ: t,
		el:  el,
		eid: eid,
	}, nil
}

func (w *eventlogWriter) Write(bs []byte) (n int, err error) {
	if w.typ&EventLogInfo == EventLogInfo {
		if err = w.el.Info(w.eid, string(bs)); err != nil {
			return 0, err
		}
	}
	if w.typ&EventLogWarning == EventLogWarning {
		if err = w.el.Warning(w.eid, string(bs)); err != nil {
			return 0, err
		}
	}
	if w.typ&EventLogError == EventLogError {
		if err = w.el.Error(w.eid, string(bs)); err != nil {
			return 0, err
		}
	}

	return len(bs), nil
}

func (w *eventlogWriter) Close() error {
	if w.closed {
		return nil
	}

	w.closed = true
	return w.el.Close()
}
