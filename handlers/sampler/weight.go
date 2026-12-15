// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package sampler

import (
	"math/rand/v2"

	"github.com/issue9/logs/v8"
)

type weightStrategy struct {
	weights [logs.LevelFatal + 1]int8
	total   int16 // 所有权重的总和，在此值之内生成随机数。
}

// NewWeightStrategy 按权重分配采样数量
//
// weight 权重比例，如果为 0、负数或是未设置都表示不采样该级别的数据。
func NewWeightStrategy(weight map[logs.Level]int8) Strategy {
	s := &weightStrategy{}

	for level, w := range weight {
		if !logs.IsValidLevel(level) || w <= 0 {
			continue
		}

		s.weights[level] = w
		s.total += int16(w)
	}

	return s
}

func (s *weightStrategy) ShouldSample(r *logs.Record) bool {
	if r == nil || s.total <= 0 {
		return false
	}

	level := r.Level()
	if !logs.IsValidLevel(level) {
		return false
	}

	w := s.weights[level]
	if w <= 0 {
		return false
	}
	if int16(w) >= s.total {
		return true
	}

	return rand.N(s.total) < int16(w)
}
