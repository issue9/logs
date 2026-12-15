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
// rate 为采样率，必须介于 [0-1] 之间。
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
