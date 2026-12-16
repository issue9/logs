// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"testing"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
)

func TestTermHandler(t *testing.T) {
	a := assert.New(t, false)
	layout := time.TimeOnly
	now := time.Now()

	buf := new(bytes.Buffer)
	l := logs.New(NewTerm(buf, WithTermTimeLayout(layout)), logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...))
	e := l.WARN().NewRecord()
	initRecord(e, now)
	e.With("m1", marshalObject("m1"))
	l.Handler().Handle(e, nil, nil)
	a.Equal(buf.String(), "[\033[33;49mWARN\033[0m] "+now.Format(layout)+" path.go:20\tmsg k1=v1 k2=v2 m1=m1\n")
}
