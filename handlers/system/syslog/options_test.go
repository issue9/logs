// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !drawin

package syslog

import (
	"net"
	"os"
	"testing"

	"github.com/issue9/assert/v6"
)

func dialer(network, address string) Dialer {
	return func() (net.Conn, error) { return net.Dial(network, address) }
}

func newUDPListener(a *assert.Assertion) net.PacketConn {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	a.NotError(err)
	return pc
}

func TestBuildOptions(t *testing.T) {
	a := assert.New(t, false)

	a.PanicString(func() {
		buildOptions()
	}, "必须指定 WithDialer")

	o := buildOptions(WithDialer(dialer("unix", "/var/log")))
	a.StrictEqual(o.facility, FacilityUser).
		NotNil(o.dialer)
	hostname, err := os.Hostname()
	a.NotError(err).Equal(hostname, o.hostname).Empty(o.appName)

	o = buildOptions(WithDialer(dialer("unix", "/var/log")), WithFacility(FacilityKernel))
	a.StrictEqual(o.facility, FacilityKernel)
}
