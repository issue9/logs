// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !drawin

package syslog

import (
	"net"
	"os"
	"sync"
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

	// 所有由同一个根 Handler 派生的对象共用一条连接。connMux 同时保护 conn 和 refs。

	connMux  sync.Mutex
	conn     net.Conn
	connRefs int
}

type Option func(*options)

func buildOptions(o ...Option) *options {
	opts := &options{facility: FacilityUser}
	for _, opt := range o {
		opt(opts)
	}

	if opts.dialer == nil {
		panic("必须指定 WithDialer")
	}

	if opts.hostname == "" {
		opts.hostname, _ = os.Hostname()
	}

	if opts.sdid == "" {
		opts.sdid = opts.appName + "@32473"
	}

	return opts
}

// addRef 为派生的 Handler 增加一条连接引用
func (o *options) addRef() {
	o.connMux.Lock()
	o.connRefs++
	o.connMux.Unlock()
}

// releaseRef 释放派生 Handler 的连接引用，最后一个引用释放时关闭连接。
func (o *options) releaseRef() {
	o.connMux.Lock()
	defer o.connMux.Unlock()

	if o.connRefs > 0 {
		o.connRefs--
	}
	if o.connRefs == 0 {
		o.close()
	}
}

// 供根 Handler 使用：根 Handler 本身不持有引用，仅当没有派生对象存活时才关闭连接。
func (o *options) closeIfIdle() {
	o.connMux.Lock()
	defer o.connMux.Unlock()

	if o.connRefs == 0 {
		o.close()
	}
}

// 在同一个锁内完成连接的建立、写入和失败重建，保证所有派生 Handler 的写入不会交错。
func (o *options) write(b []byte) (err error) {
	o.connMux.Lock()
	defer o.connMux.Unlock()

	if o.conn == nil {
		o.conn, err = o.dialer()
		if err != nil {
			return err
		}
	}

	if _, err := o.conn.Write(b); err != nil {
		o.close()
		return err
	}

	return nil
}

func (o *options) close() {
	if o.conn != nil {
		o.conn.Close()
		o.conn = nil
	}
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
