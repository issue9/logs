// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package internal

import (
	"io"
	"net"
	"testing"

	"github.com/issue9/assert/v6"
)

func TestConn(t *testing.T) {
	a := assert.New(t, false)

	var servers []net.Conn
	conn := New(func() (net.Conn, error) {
		server, client := net.Pipe()
		servers = append(servers, server)
		go func() {
			_, _ = io.Copy(io.Discard, server)
		}()
		return client, nil
	})

	defer func() {
		for _, server := range servers {
			_ = server.Close()
		}
	}()

	first := conn.New()
	second := conn.New()
	a.StrictEqual(first, second)

	a.NotError(first.Write([]byte("first")))
	a.NotError(second.Write([]byte("second")))
	a.StrictEqual(conn.refs, 2)

	first.Free()
	a.NotError(second.Write([]byte("still connected")))
	a.StrictEqual(conn.refs, 1)
	conn.Close()
	a.StrictEqual(conn.refs, 1)

	second.Free()
	a.StrictEqual(conn.refs, 0)

	conn.Close()
	a.StrictEqual(conn.refs, 0)
}
