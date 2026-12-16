// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

package syslog

import (
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
)

func readPacket(a *assert.Assertion, pc net.PacketConn) string {
	a.NotError(pc.SetReadDeadline(time.Now().Add(3 * time.Second)))

	buf := make([]byte, 4096)
	n, _, err := pc.ReadFrom(buf)
	a.NotError(err)
	return string(buf[:n])
}

func TestHandler(t *testing.T) {
	a := assert.New(t, true)

	pc := newUDPListener(a)
	defer pc.Close()

	h := New(WithDialer(dialer("udp", pc.LocalAddr().String())), WithHostname("host"))
	a.NotNil(h)

	l := logs.New(h)
	e := l.INFO().NewRecord()
	e.AppendMessage = func(b *buffer.Buffer) { b.AppendString("msg") }
	a.NotError(h.Handle(e, nil, nil))
	_ = readPacket(a, pc)
}

func TestHandler_Handle(t *testing.T) {
	a := assert.New(t, true)

	pc := newUDPListener(a)
	defer pc.Close()

	h := New(
		WithDialer(dialer("udp", pc.LocalAddr().String())),
		WithHostname("test-host"),
		WithAppName("app"),
	)
	a.NotNil(h)

	l := logs.New(h, logs.WithAttrs(map[string]any{"root": "r"}), logs.WithLevels(logs.AllLevels()...))
	child := l.New(map[string]any{"child": "c"})
	child.WARN().NewRecord().With("rec", "x").String("hello")

	a.Equal(readPacket(a, pc), `<12>1 - test-host app - - [app@32473 root="r" child="c" rec="x"] hello`)
}

func TestHeader_Handle_OctetCounted(t *testing.T) {
	a := assert.New(t, true)

	pc := newUDPListener(a)
	defer pc.Close()

	h := New(
		WithDialer(dialer("udp", pc.LocalAddr().String())),
		WithHostname("host"),
		WithAppName("app"),
		WithOctetCounted(true), // 仅测试，实际上 udp 不是 OctetCounted
	)
	a.NotNil(h)

	// 用派生对象验证 OctetCounted 的配置能够传递给 Handler.New 生成的对象。
	l := logs.New(h, logs.WithLevels(logs.AllLevels()...))
	l.New(map[string]any{"k": "v"}).INFO().String("中文")

	// MSG-LEN 按字节数计算，且不包含前缀自身。
	msg := `<14>1 - host app - - [app@32473 k="v"] 中文`
	a.Equal(readPacket(a, pc), fmt.Sprintf("%d %s", len(msg), msg))
}
