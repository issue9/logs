// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package sampler

import (
	"math/rand/v2"

	"github.com/issue9/logs/v8"
)

// NewUniformStrategy 声明一个均匀采样策略
func NewUniformStrategy(rate float32) Strategy {
	return StrategyFunc(func(r *logs.Record) bool {
		if r == nil || !logs.IsValidLevel(r.Level()) {
			return false
		}
		return rand.Float32() > rate
	})
}
