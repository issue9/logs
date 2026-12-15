// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package sampler

import (
	"math/rand/v2"

	"github.com/issue9/logs/v8"
)

// NewUniformStrategy 声明一个均匀采样策略
//
// rate 为采样率，取值 [0,1]，0 表示全部拒绝，1 表示全部采样。小于 0 按 0 处理，大于 1 按 1 处理。
func NewUniformStrategy(rate float32) Strategy {
	if rate < 0 {
		rate = 0
	} else if rate > 1 {
		rate = 1
	}
	rate = 1 - rate

	return StrategyFunc(func(r *logs.Record) bool {
		if r == nil || !logs.IsValidLevel(r.Level()) {
			return false
		}
		return rand.Float32() > rate
	})
}
