// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"github.com/issue9/localeutil"

	"github.com/issue9/logs/v8"
)

func dispatch() logs.Handler {
	return Dispatch(map[logs.Level]logs.Handler{
		logs.LevelInfo:  NewText(new(bytes.Buffer)),
		logs.LevelDebug: NewJSON(new(bytes.Buffer)),
		logs.LevelTrace: NewJSON(new(bytes.Buffer)),
		logs.LevelWarn:  NewJSON(new(bytes.Buffer)),
		logs.LevelError: NewJSON(new(bytes.Buffer)),
		logs.LevelFatal: NewJSON(new(bytes.Buffer)),
	})
}

func merge() logs.Handler { return Merge(NewJSON(&bytes.Buffer{}), NewText(&bytes.Buffer{})) }

func BenchmarkHandler_Prepare(b *testing.B) {
	//b.Run("NOP", func(b *testing.B) { benchmarkHandler_Prepare(b, NewNop()) })
	b.Run("JSON", func(b *testing.B) { benchmarkHandler_Prepare(b, NewJSON(&bytes.Buffer{})) })
	b.Run("Text", func(b *testing.B) { benchmarkHandler_Prepare(b, NewText(&bytes.Buffer{})) })
	b.Run("Term", func(b *testing.B) { benchmarkHandler_Prepare(b, NewTerm(&bytes.Buffer{})) })
	b.Run("Merge", func(b *testing.B) { benchmarkHandler_Prepare(b, merge()) })
	b.Run("Dispatch", func(b *testing.B) { benchmarkHandler_Prepare(b, dispatch()) })
}

func BenchmarkHandler_Handle(b *testing.B) {
	//b.Run("Nop", func(b *testing.B) { benchHandler_Handle(NewNop(), b) })
	b.Run("JSON", func(b *testing.B) { benchHandler_Handle(NewJSON(new(bytes.Buffer)), b) })
	b.Run("Text", func(b *testing.B) { benchHandler_Handle(NewText(new(bytes.Buffer)), b) })
	b.Run("Term", func(b *testing.B) { benchHandler_Handle(NewTerm(new(bytes.Buffer)), b) })
	b.Run("Merge", func(b *testing.B) { benchHandler_Handle(merge(), b) })
	b.Run("Dispatch", func(b *testing.B) { benchHandler_Handle(dispatch(), b) })
}

func benchmarkHandler_Prepare(b *testing.B, h logs.Handler) {
	a := assert.New(b, false)
	l := logs.New(h, logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...))
	a.NotNil(l)
	now := time.Now()

	b.Run("attrs=1", func(b *testing.B) {
		a := a.New(b)
		b.ReportAllocs()
		var dest []byte
		var err error
		for b.Loop() {
			dest, err = h.Prepare(dest, []logs.Attr{{K: "k1", V: 1}})
			dest = dest[:0]
		}
		a.NotError(err).NotNil(dest)
	})

	b.Run("attrs=3", func(b *testing.B) {
		a := a.New(b)
		b.ReportAllocs()
		var dest []byte
		var err error
		for b.Loop() {
			dest, err = h.Prepare(dest, []logs.Attr{{K: "k1", V: 1}, {K: "k2", V: 2}, {K: "K3", V: now}})
			dest = dest[:0]
		}
		a.NotError(err).NotNil(dest)
	})

	b.Run("attrs=5", func(b *testing.B) {
		a := a.New(b)
		b.ReportAllocs()
		var dest []byte
		var err error
		for b.Loop() {
			dest, err = h.Prepare(dest, []logs.Attr{{K: "k1", V: 1}, {K: "k2", V: 2}, {K: "K3", V: now}, {K: "K4", V: 4}, {K: "k5", V: 5}})
			dest = dest[:0]
		}
		a.NotError(err).NotNil(dest)
	})
}

func benchHandler_Handle(h logs.Handler, b *testing.B) {
	l := logs.New(h, logs.WithLevels(logs.LevelError), logs.WithCreated(true), logs.WithLocation(true), logs.WithLevels(logs.AllLevels()...))
	err := l.ERROR()
	now := time.Now()

	b.Run("attr=nil", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			err.String("err")
		}
	})

	b.Run("attr=3", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			e := err.NewRecord().With("k1", "v1").With("k2", now).With("k3", localeutil.Phrase("lang"))
			e.String("err")
		}
	})
	b.Run("attr=5", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			e := err.NewRecord().With("k1", "v1").With("k2", now).With("k3", localeutil.Phrase("lang")).With("k4", time.Now()).With("k5", nil)
			e.String("err")
		}
	})
}
