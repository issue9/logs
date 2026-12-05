// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package internal

import (
	"net"
	"sync"
)

// Conn 链接管理
//
// NOTE: 调用方要保证 New 和 Free 是成对出现的。否则无法保证链接是否会被正确释放。
type Conn struct {
	dial func() (net.Conn, error)
	mu   sync.Mutex
	conn net.Conn
	refs int
}

func New(d func() (net.Conn, error)) *Conn { return &Conn{dial: d} }

// New 创建新的链接
//
// 并不会真的创建新的链接，而是为计数器加上 1。
func (c *Conn) New() *Conn {
	c.mu.Lock()
	c.refs++
	c.mu.Unlock()
	return c
}

// Free 释放当前链接
//
// 只有计数器归零才会真正地释放链接。
func (c *Conn) Free() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.refs > 0 {
		c.refs--
		if c.refs == 0 {
			c.close()
		}
	}
}

// Close 关闭链接
//
// 只有计数器为零时才会关闭链接。与 [Conn.Free] 的区别是不会减少计数器的值。
func (c *Conn) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.refs == 0 {
		c.close()
	}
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
