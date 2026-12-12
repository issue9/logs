// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import "github.com/issue9/logs/v8"

type systemOptions struct {
	fallback logs.Handler
}

type SystemOption = func(*systemOptions)

// WithSystemFallback 当当前系统的日志系统无法使用时的降级方案
//
// 并不是所有的函数都支持该选项，只有以下系统对应的 [NewSystem] 支持：
//   - plan9
//   - darwin
//   - windows
func WithSystemFallback(h logs.Handler) SystemOption {
	return func(o *systemOptions) {
		o.fallback = h
	}
}

func buildSystemOptions(o ...SystemOption) *systemOptions {
	ret := &systemOptions{}
	for _, opt := range o {
		opt(ret)
	}
	return ret
}
