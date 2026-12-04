// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build unix && !linux

package system

import (
	"net"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/system/syslog"
)

func New() logs.Handler {
	return syslog.New(syslog.WithDialer(func() (net.Conn, error) { return net.Dial("unixgram", "/dev/log") }))
}
