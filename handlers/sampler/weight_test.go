// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package sampler

import (
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
)

func TestWeightStrategy(t *testing.T) {
	l := logs.New(handlers.NewNop())

	t.Run("零或负数", func(t *testing.T) {
		a := assert.New(t, false)
		s := NewWeightStrategy(map[logs.Level]int8{
			logs.LevelInfo: 0,
			logs.LevelWarn: -1,
		})

		a.False(s.ShouldSample(l.INFO().NewRecord()), "weight 为 0 时不应采样").
			False(s.ShouldSample(l.WARN().NewRecord()), "weight 为负数时不应采样")
	})

	t.Run("单个", func(t *testing.T) {
		a := assert.New(t, false)
		s := NewWeightStrategy(map[logs.Level]int8{
			logs.LevelError: 10,
		})

		a.True(s.ShouldSample(l.ERROR().NewRecord()), "正权重且该级别唯一时应采样").
			False(s.ShouldSample(l.INFO().NewRecord()), "未配置权重的级别不应采样")
	})

	t.Run("多个", func(t *testing.T) {
		a := assert.New(t, false)
		s := NewWeightStrategy(map[logs.Level]int8{
			logs.LevelInfo:  1,
			logs.LevelError: 3,
		})

		const count = 10000
		infoAccepted := 0
		for range count {
			if s.ShouldSample(l.INFO().NewRecord()) {
				infoAccepted++
			}
		}
		errorAccepted := 0
		for range count {
			if s.ShouldSample(l.ERROR().NewRecord()) {
				errorAccepted++
			}
		}

		a.True(infoAccepted >= 1500 && infoAccepted <= 3500, "INFO 接受数量超出合理范围: %d", infoAccepted).
			True(errorAccepted >= 6500 && errorAccepted <= 8500, "ERROR 接受数量超出合理范围: %d", errorAccepted)
	})

	t.Run("nil-record", func(t *testing.T) {
		a := assert.New(t, false)
		s := NewWeightStrategy(map[logs.Level]int8{
			logs.LevelInfo: 1,
		})
		a.False(s.ShouldSample(nil), "空记录不应采样")
	})
}
