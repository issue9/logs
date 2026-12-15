// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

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

	o := buildOptions()
	a.NotNil(o.dialer)

	o = buildOptions(WithDialer(LocalDial))
	a.StrictEqual(o.facility, FacilityUser).
		NotNil(o.dialer)
	hostname, err := os.Hostname()
	a.NotError(err).
		Equal(hostname, o.hostname).
		Empty(o.appName).
		Equal(o.sdid, "logs@32473")

	o = buildOptions(WithDialer(LocalDial), WithFacility(FacilityKernel))
	a.StrictEqual(o.facility, FacilityKernel)
}
