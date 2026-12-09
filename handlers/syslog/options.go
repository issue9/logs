// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

package syslog

import (
	"net"
	"os"

	"github.com/issue9/logs/v8/handlers/internal"
)

// Dialer 创建连接日志服务的函数类型
type Dialer func() (net.Conn, error)

// LocalDial 尝试创建本地日志的链接
func LocalDial() (net.Conn, error) {
	networks := []string{"unixgram", "unix"}
	address := []string{"/dev/log", "/var/run/syslog", "/var/run/log"}

	var lastErr error
	for _, nt := range networks {
		for _, addr := range address {
			if conn, err := net.Dial(nt, addr); err != nil {
				lastErr = err
				continue
			} else {
				return conn, nil
			}
		}
	}
	return nil, lastErr
}

type options struct {
	dialer       Dialer
	hostname     string
	appName      string
	procIDName   string
	msgIDName    string
	sdid         string
	facility     Facility
	octetCounted bool

	conn *internal.Conn
}

type Option func(*options)

func buildOptions(o ...Option) *options {
	opts := &options{facility: FacilityUser}
	for _, opt := range o {
		opt(opts)
	}

	if opts.dialer == nil {
		opts.dialer = LocalDial
	}
	opts.conn = internal.NewConn(opts.dialer)

	if opts.hostname == "" {
		opts.hostname, _ = os.Hostname()
	}

	if opts.sdid == "" {
		if opts.appName != "" {
			opts.sdid = opts.appName + "@32473"
		} else {
			opts.sdid = "logs@32473"
		}
	}

	return opts
}

// WithDialer 指定创建连接的函数
//
// 如果为空，则会使用 [LocalDial] 作为默认值。
func WithDialer(d Dialer) Option { return func(o *options) { o.dialer = d } }

// WithSDID 指定 SD-ID
//
// 如果没有指定 SD-ID，则会使用 app-name@32473 作为 STRUCTURED-DATA 的名称
func WithSDID(sdid string) Option { return func(o *options) { o.sdid = sdid } }

// WithHostname 指定 HOSTNAME 字段
//
// 如果未指定会自动获取本机名称。
func WithHostname(v string) Option { return func(o *options) { o.hostname = v } }

// WithAppName 指定 APP-NAME 字段
func WithAppName(v string) Option { return func(o *options) { o.appName = v } }

// WithProcIDName 指定从同名属性中取值作为 PROCID
func WithProcIDName(v string) Option { return func(o *options) { o.procIDName = v } }

// WithMsgIDName 指定从同名属性中取值作为 MSGID
func WithMsgIDName(v string) Option { return func(o *options) { o.msgIDName = v } }

// WithFacility 指定消息的分类
//
// 未指定时默认为 [FacilityUser]。
func WithFacility(v Facility) Option { return func(o *options) { o.facility = v } }

// WithOctetCounted 是否启用 RFC6587 的八位计数分帧
//
// 如果 [WithDialer] 返回的是流式连接可能需要开启。
func WithOctetCounted(v bool) Option { return func(o *options) { o.octetCounted = v } }
