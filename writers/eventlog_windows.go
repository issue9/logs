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
)

type eventlogWriter struct {
	el     *eventlog.Log
	typ    int
	closed bool
}

func NewEventLog(t int, source, host string) (w io.WriteCloser, err error) {
	var el *eventlog.Log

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
	}, nil
}

func (w *eventlogWriter) Write(bs []byte) (n int, err error) {
	if w.typ&EventLogInfo == EventLogInfo {
		err = w.el.Info(EventLogInfo, string(bs))
	}
	if w.typ&EventLogWarning == EventLogWarning {
		err = w.el.Warning(EventLogWarning, string(bs))
	}
	if w.typ&EventLogError == EventLogError {
		err = w.el.Error(EventLogError, string(bs))
	}
	if err != nil {
		return 0, err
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
