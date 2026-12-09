// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package internal

import (
	"net"
	"sync"
)

// Conn 链接管理
type Conn struct {
	dial func() (net.Conn, error)
	mu   sync.Mutex
	conn net.Conn
}

func NewConn(d func() (net.Conn, error)) *Conn { return &Conn{dial: d} }

// Close 关闭链接
func (c *Conn) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.close()
}

func (c *Conn) Write(bs []byte) (err error) {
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

// 由调用方持有锁
func (c *Conn) close() {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
	}
}
