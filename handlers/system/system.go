// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

// Package system 提供对接系统日志相关的功能
package system

import "github.com/issue9/logs/v8"

type options struct {
	fallback logs.Handler
}

type Option = func(*options)

// WithFallback 当当前系统的日志系统无法使用时的降级方案
//
// 并不是所有的函数都支持该选项，只有以下系统对应的 [NewSystem] 支持：
//   - plan9
//   - darwin
//   - windows
func WithFallback(h logs.Handler) Option {
	return func(o *options) {
		o.fallback = h
	}
}

func buildOptions(o ...Option) *options {
	ret := &options{}
	for _, opt := range o {
		opt(ret)
	}
	return ret
}
