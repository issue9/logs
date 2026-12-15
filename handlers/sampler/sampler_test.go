// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package sampler

import (
	"bytes"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/buffer"
	"github.com/issue9/logs/v8/handlers"
)

type errorWriter struct {
	err error
}

func (w *errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestStrategyFunc(t *testing.T) {
	a := assert.New(t, false)
	l := logs.New(handlers.NewNop())

	s := StrategyFunc(func(r *logs.Record) bool {
		return r != nil && r.Level() == logs.LevelWarn
	})

	a.True(s.ShouldSample(l.WARN().NewRecord())).
		False(s.ShouldSample(l.INFO().NewRecord())).
		False(s.ShouldSample(nil))
}

func TestSampler_Handle(t *testing.T) {
	a := assert.New(t, true)
	l := logs.New(handlers.NewNop())

	record := func() *logs.Record {
		r := l.WARN().NewRecord()
		r.AppendMessage = func(b *buffer.Buffer) { b.AppendString("msg") }
		return r
	}

	t.Run("true", func(t *testing.T) {
		a = a.New(t)
		buf := new(bytes.Buffer)
		h := handlers.NewText(buf)
		s := New(h, StrategyFunc(func(*logs.Record) bool { return true }))

		a.NotError(s.Handle(record(), []byte(" k=v"), nil))
		a.Equal(buf.String(), "[WARN] msg k=v\n")
	})

	t.Run("false", func(t *testing.T) {
		a = a.New(t)
		buf := new(bytes.Buffer)
		h := handlers.NewText(buf)
		s := New(h, StrategyFunc(func(*logs.Record) bool { return false }))

		a.NotError(s.Handle(record(), nil, nil))
		a.Empty(buf.String())
	})
}

func TestSampler_Prepare(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		a := assert.New(t, true)
		h := handlers.NewText(new(bytes.Buffer))
		s := New(h, StrategyFunc(func(*logs.Record) bool { return true }))
		dest := []byte("dest")
		attrs := []logs.Attr{{K: "k", V: 1}}

		got, err := s.Prepare(dest, attrs)
		a.NotError(err).Equal(got, []byte("dest k=1"))
	})

	t.Run("false", func(t *testing.T) {
		a := assert.New(t, true)
		h := handlers.NewText(new(bytes.Buffer))
		s := New(h, StrategyFunc(func(*logs.Record) bool { return false }))
		dest := []byte("dest")
		attrs := []logs.Attr{{K: "k", V: 1}}

		got, err := s.Prepare(dest, attrs)
		a.NotError(err).Equal(got, []byte("dest k=1"))
	})
}
