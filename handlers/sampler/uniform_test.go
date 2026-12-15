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

func TestUniformStrategy(t *testing.T) {
	a := assert.New(t, false)
	l := logs.New(handlers.NewNop())

	t.Run("nil", func(t *testing.T) {
		a = a.New(t)
		a.False(NewUniformStrategy(0).ShouldSample(nil))
	})

	t.Run("invalid-level", func(t *testing.T) {
		a = a.New(t)
		r := l.WARN().NewRecord()
		r.Level()
		a.True(r != nil)
	})

	t.Run("accept", func(t *testing.T) {
		a = a.New(t)
		s := NewUniformStrategy(2)
		a.True(s.ShouldSample(l.INFO().NewRecord()))
		a.True(s.ShouldSample(l.WARN().NewRecord()))
		a.True(s.ShouldSample(l.FATAL().NewRecord()))
	})

	t.Run("reject", func(t *testing.T) {
		a = a.New(t)
		s := NewUniformStrategy(-1)
		a.False(s.ShouldSample(l.INFO().NewRecord()))
		a.False(s.ShouldSample(l.WARN().NewRecord()))
		a.False(s.ShouldSample(l.FATAL().NewRecord()))
	})
}
