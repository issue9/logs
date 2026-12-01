// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package writers

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
)

var _ io.Writer = &smtpWriter{}

type smtpStubResult struct {
	auth       string
	from       string
	recipients []string
	message    string
	err        error
}

func TestSMTP_Write(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	done := make(chan smtpStubResult, 1)
	go func() { done <- serveSMTPStub(listener) }()

	const (
		username  = "sender@example.test"
		password  = "local-password"
		recipient = "recipient@example.test"
		subject   = "local SMTP test"
		body      = "first line\r\nsecond line\r\n"
	)

	a := assert.New(t, false)

	writer := NewSMTP(username, password, subject, listener.Addr().String(), []string{recipient})
	n, err := writer.Write([]byte(body))
	a.NotError(err).Length(body, n)

	select {
	case result := <-done:
		a.Nil(result.err).
			Equal(result.auth, "\x00"+username+"\x00"+password).
			Equal(result.from, username).
			True(len(result.recipients) == 1 && result.recipients[0] == recipient)

		for _, want := range []string{
			"To: " + recipient + "\r\n",
			"From: " + username + "\r\n",
			"Subject: " + subject + "\r\n",
			body,
		} {
			a.Contains(result.message, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for SMTP stub")
	}
}

func serveSMTPStub(listener net.Listener) (result smtpStubResult) {
	conn, err := listener.Accept()
	if err != nil {
		result.err = err
		return result
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		result.err = err
		return result
	}

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)
	reply := func(message string) error {
		if _, err := io.WriteString(writer, message); err != nil {
			return err
		}
		return writer.Flush()
	}

	if err := reply("220 localhost ESMTP\r\n"); err != nil {
		result.err = err
		return result
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			result.err = err
			return result
		}

		fields := strings.Fields(line)
		if len(fields) == 0 {
			result.err = fmt.Errorf("empty SMTP command")
			return result
		}

		switch strings.ToUpper(fields[0]) {
		case "EHLO", "HELO":
			err = reply("250-localhost\r\n250-AUTH PLAIN\r\n250 SIZE 1048576\r\n")
		case "AUTH":
			if len(fields) != 3 || !strings.EqualFold(fields[1], "PLAIN") {
				result.err = fmt.Errorf("unexpected AUTH command: %s", strings.TrimSpace(line))
				return result
			}

			var payload []byte
			payload, result.err = base64.StdEncoding.DecodeString(fields[2])
			if result.err != nil {
				return result
			}
			result.auth = string(payload)
			err = reply("235 2.7.0 Authentication successful\r\n")
		case "MAIL":
			if len(fields) < 2 {
				result.err = fmt.Errorf("invalid MAIL command: %s", strings.TrimSpace(line))
				return result
			}
			result.from = smtpCommandAddress(fields[1], "FROM:")
			err = reply("250 2.1.0 Sender accepted\r\n")
		case "RCPT":
			if len(fields) < 2 {
				result.err = fmt.Errorf("invalid RCPT command: %s", strings.TrimSpace(line))
				return result
			}
			result.recipients = append(result.recipients, smtpCommandAddress(fields[1], "TO:"))
			err = reply("250 2.1.5 Recipient accepted\r\n")
		case "DATA":
			if err = reply("354 End data with <CR><LF>.<CR><LF>\r\n"); err != nil {
				result.err = err
				return result
			}

			var message strings.Builder
			for {
				line, err = reader.ReadString('\n')
				if err != nil {
					result.err = err
					return result
				}
				if line == ".\r\n" {
					break
				}
				if strings.HasPrefix(line, "..") {
					line = line[1:]
				}
				message.WriteString(line)
			}
			result.message = message.String()
			err = reply("250 2.0.0 Message accepted\r\n")
		case "QUIT":
			result.err = reply("221 2.0.0 Bye\r\n")
			return result
		default:
			result.err = fmt.Errorf("unexpected SMTP command: %s", strings.TrimSpace(line))
			return result
		}

		if err != nil {
			result.err = err
			return result
		}
	}
}

func smtpCommandAddress(arg, prefix string) string {
	arg = strings.TrimPrefix(arg, prefix)
	arg = strings.TrimPrefix(arg, "<")
	return strings.TrimSuffix(arg, ">")
}
