// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

// Package sampler 提供采样相关的 [logs.Handler] 实现
package sampler

import "github.com/issue9/logs/v8"

// Strategy 日志的采样策略
type Strategy interface {
	// ShouldSample 当前记录是否需要采样
	ShouldSample(*logs.Record) bool
}

type StrategyFunc func(*logs.Record) bool

func (f StrategyFunc) ShouldSample(r *logs.Record) bool { return f(r) }

type samplerHandler struct {
	h  logs.Handler
	ss Strategy
}

// New 声明一个带采样策略的 [logs.Handler] 实现
//
// h 实际上的日志输出对象，所有通过采样策略的日志由 h 执行写入，
// 同时 h.Free 也会在实例中被调用，外部不应该再使用。
// m 为策略组，只有该组的所有策略都返回 true 时才算需要采样。
//
// NOTE: 该实现必须要包含在所有 [logs.Handler] 的外层。
func New(h logs.Handler, m ...Strategy) logs.Handler {
	return &samplerHandler{
		h: h,
		ss: StrategyFunc(func(r *logs.Record) bool {
			for _, mm := range m {
				if !mm.ShouldSample(r) {
					return false
				}
			}
			return true
		}),
	}
}

func (h *samplerHandler) Handle(r *logs.Record, attrs []byte, rawAttrs []logs.Attr) error {
	if h.ss.ShouldSample(r) {
		return h.h.Handle(r, attrs, rawAttrs)
	}
	return nil
}

func (h *samplerHandler) Prepare(dest []byte, attrs []logs.Attr) ([]byte, error) {
	return h.h.Prepare(dest, attrs)
}

func (h *samplerHandler) Free() { h.h.Free() }
