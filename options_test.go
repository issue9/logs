// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"testing"

	"github.com/issue9/assert/v6"
)

func TestBuildOptions(t *testing.T) {
	a := assert.New(t, false)

	t.Run("默认值", func(t *testing.T) {
		a := a.New(t)
		o := buildOptions(nil)
		a.NotNil(o).
			NotZero(o.levels).
			NotNil(o.errhandler).
			False(o.Detail())
	})

	t.Run("自定义", func(t *testing.T) {
		a := a.New(t)
		o := buildOptions(nil, WithDetail(true), WithLevels(LevelDebug, LevelError))
		a.NotNil(o).
			Equal(o.levels, levels2Uint8([]Level{LevelDebug, LevelError})).
			True(o.Detail())
	})
}
