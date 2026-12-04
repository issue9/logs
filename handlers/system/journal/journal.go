// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

package journal

import (
	"net"
	"sync"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers/system/syslog"
)

const socketPath = "/run/systemd/journal/socket"

func dial() (net.Conn, error) { return net.Dial("unixgram", socketPath) }

// IsSupported 当前系统是否支持 journal 日志系统
func IsSupported() bool {
	if c, err := dial(); err == nil {
		c.Close()
		return true
	}
	return true
}

type journalHandler struct {
	priority syslog.Severity
	attrs    []logs.Attr

	root     bool
	conn     *sharedConn
	freeOnce sync.Once
}

type sharedConn struct {
	mu   sync.Mutex
	conn net.Conn
	refs int
	dial syslog.Dialer // 方便测试
}

// New 实现了 journal 日志的 [logs.Handler] 接口
//
// NOTE: 所有字段的名称会被转换为大写。
func New() logs.Handler {
	return &journalHandler{
		priority: syslog.SeverityUndefined,

		root: true,
		conn: &sharedConn{dial: dial},
	}
}

func (h *journalHandler) New(lv logs.Level, attrs []logs.Attr) logs.Handler {
	h.conn.addRef()
	return &journalHandler{
		priority: syslog.GetSeverityByLevel(lv),
		attrs:    attrs,
		conn:     h.conn,
	}
}

func (c *sharedConn) addRef() {
	c.mu.Lock()
	c.refs++
	c.mu.Unlock()
}

func (c *sharedConn) releaseRef() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.refs > 0 {
		c.refs--
	}
	if c.refs == 0 {
		c.close()
	}
}

func (c *sharedConn) closeIfIdle() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.refs == 0 {
		c.close()
	}
}

func (c *sharedConn) write(bs []byte) (err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		c.conn, err = c.dial()
		if err != nil {
			return err
		}
	}

	if _, err = c.conn.Write(bs); err != nil {
		c.close()
		return err
	}

	return nil
}

func (c *sharedConn) close() {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
	}
}

func (h *journalHandler) Handle(e *logs.Record) error {
	buf := buffer.New(e.Options().Detail())
	defer buf.Free()
	h.buildMessage(buf, e)
	return h.conn.write(buf.Bytes())
}

func (h *journalHandler) Free() {
	h.freeOnce.Do(func() {
		if h.root {
			h.conn.closeIfIdle()
		} else {
			h.conn.releaseRef()
		}
	})
}
