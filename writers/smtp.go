// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package writers

import (
	"net"
	"net/smtp"
	"strings"

	"github.com/issue9/errwrap"
)

// SMTP 实现 [io.Writer] 接口的邮件发送
type SMTP struct {
	username string   // smtp 账号
	password string   // smtp 密码
	host     string   // smtp 主机，需要带上端口
	sendTo   []string // 接收者。
	subject  string   // 邮件主题。

	cache []byte // 邮件头的缓存

	auth smtp.Auth
}

// NewSMTP 新建 SMTP 对象
//
// username 为smtp 的账号；
// password 为 smtp 对应的密码；
// subject 为发送邮件的主题；
// host 为 smtp 的主机地址，需要带上端口号；
// sendTo 为接收者的地址。
func NewSMTP(username, password, subject, host string, sendTo []string) *SMTP {
	ret := &SMTP{
		username: username,
		password: password,
		subject:  subject,
		host:     host,
		sendTo:   sendTo,
	}
	ret.init()

	return ret
}

// 初始化一些基本内容
//
// 像 To,From 这些内容都是固定的，可以先写入到缓存中，这样
// 这后就不需要再次构造这些内容。
func (s *SMTP) init() {
	cache := errwrap.Buffer{}
	cache.Grow(1024)

	// to
	cache.WString("To: ").WString(strings.Join(s.sendTo, ";")).WString("\r\n")

	// from
	cache.WString("From: ").WString(s.username).WString("\r\n")

	// subject
	cache.WString("Subject: ").WString(s.subject).WString("\r\n")

	// mime-version
	cache.WString("MIME-Version: ").WString("1.0\r\n")

	// contentType
	cache.WString(`Content-Type: text/plain; charset="utf-8"`).WString("\r\n\r\n")

	s.cache = cache.Bytes()

	// 去掉端口部分
	h, _, err := net.SplitHostPort(s.host)
	if err != nil {
		panic(err)
	}
	s.auth = smtp.PlainAuth("", s.username, s.password, h)
}

func (s *SMTP) Write(msg []byte) (int, error) {
	data := make([]byte, len(s.cache)+len(msg))
	pos := copy(data, s.cache)
	copy(data[pos:], msg)

	err := smtp.SendMail(
		s.host,
		s.auth,
		s.username,
		s.sendTo,
		data,
	)

	return len(msg), err
}
