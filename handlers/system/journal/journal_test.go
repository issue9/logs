// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build linux

package journal

import (
	"io"
	"net"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/logs/v8"
)

func TestJournalHandlers_ShareConnection(t *testing.T) {
	a := assert.New(t, false)
	root := New().(*journalHandler)
	defer root.Free()

	var dialCount int
	var servers []net.Conn
	root.conn.dial = func() (net.Conn, error) {
		dialCount++
		server, client := net.Pipe()
		servers = append(servers, server)
		go func() {
			_, _ = io.Copy(io.Discard, server)
		}()
		return client, nil
	}
	defer func() {
		for _, server := range servers {
			_ = server.Close()
		}
	}()

	first := root.New(logs.LevelInfo, nil).(*journalHandler)
	second := root.New(logs.LevelWarn, nil).(*journalHandler)
	a.StrictEqual(first.conn, second.conn)

	a.NotError(first.conn.write([]byte("first")))
	a.NotError(second.conn.write([]byte("second")))
	a.Equal(dialCount, 1)

	first.Free()
	first.Free()
	a.NotError(second.conn.write([]byte("still connected")))
	a.Equal(dialCount, 1)

	second.Free()
	second.Free()
	last := root.New(logs.LevelError, nil).(*journalHandler)
	a.NotError(last.conn.write([]byte("reconnected")))
	a.Equal(dialCount, 2)
	last.Free()
}
