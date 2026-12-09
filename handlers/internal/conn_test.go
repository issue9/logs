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
	conn := NewConn(func() (net.Conn, error) {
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

	a.NotError(conn.Write([]byte("first")))
	a.NotError(conn.Write([]byte("second")))
	conn.Close()

	a.NotError(conn.Write([]byte("still connected")))
}
