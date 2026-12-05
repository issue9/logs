// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build windows

package system

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers/system/eventlog"
)

// New 创建适合 windows 的系统日志接口
//
// source 会采用可执行文件的文件名。如果需要更多的自定义选项，可使用 [eventlog.New] 方法。
func New() logs.Handler {
	source, err := os.Executable()
	if err != nil {
		panic(err)
	}

	source = filepath.Base(source)
	ext := path.Ext(source)
	source = strings.TrimSuffix(source, ext)

	h, err := eventlog.New(source, "", 0, "")
	if err != nil {
		panic(err)
	}
	return h
}
