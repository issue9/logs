// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js

package syslog

import (
	"net"
	"os"
)

// Dialer 创建连接日志服务的函数类型
type Dialer func() (net.Conn, error)

type options struct {
	dialer       Dialer
	hostname     string
	appName      string
	procIDName   string
	msgIDName    string
	sdid         string
	facility     Facility
	octetCounted bool
}

type Option func(*options)

func buildOptions(o ...Option) *options {
	opts := &options{facility: FacilityUser}
	for _, opt := range o {
		opt(opts)
	}

	if opts.hostname == "" {
		opts.hostname, _ = os.Hostname()
	}

	if opts.sdid == "" {
		opts.sdid = opts.appName + "@32473"
	}

	if opts.dialer == nil {
		panic("必须指定 WithDialer")
	}

	return opts
}

// WithDialer 指定创建连接的函数
//
// NOTE: 此项必须设置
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
