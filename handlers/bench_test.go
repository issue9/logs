// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"bytes"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/localeutil"

	"github.com/issue9/logs/v8"
)

func BenchmarkLogs_New(b *testing.B) {
	b.Run("NOP", func(b *testing.B) { benchmarkLogs_New(b, NewNop()) })
	b.Run("JSON", func(b *testing.B) { benchmarkLogs_New(b, NewJSON(&bytes.Buffer{})) })
	b.Run("Text", func(b *testing.B) { benchmarkLogs_New(b, NewText(&bytes.Buffer{}, "")) })
	b.Run("Term", func(b *testing.B) { benchmarkLogs_New(b, NewTerm(&bytes.Buffer{}, nil, "")) })
}

func benchmarkLogs_New(b *testing.B, h logs.Handler) {
	a := assert.New(b, false)
	l := logs.New(h)
	a.NotNil(l)

	b.Run("attrs=nil", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ll := l.New(nil)
			ll.Free()
		}
	})

	b.Run("attrs=[]", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ll := l.New(map[string]any{})
			ll.Free()
		}
	})

	b.Run("attrs=1", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ll := l.New(map[string]any{"k1": 1})
			ll.Free()
		}
	})

	b.Run("attrs=3", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ll := l.New(map[string]any{"k1": 1, "k2": 2, "k3": 3})
			ll.Free()
		}
	})

	b.Run("attrs=5", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ll := l.New(map[string]any{"k1": 1, "k2": 2, "k3": 3, "k4": 4, "k5": 5})
			ll.Free()
		}
	})
}

func BenchmarkMerge(b *testing.B) {
	benchHandler(Merge(NewText(new(bytes.Buffer), ""), NewJSON(new(bytes.Buffer))), b)
}

func BenchmarkDispatch(b *testing.B) {
	benchHandler(Dispatch(map[logs.Level]logs.Handler{
		logs.LevelInfo:  NewText(new(bytes.Buffer), ""),
		logs.LevelDebug: NewJSON(new(bytes.Buffer)),
		logs.LevelTrace: NewJSON(new(bytes.Buffer)),
		logs.LevelWarn:  NewJSON(new(bytes.Buffer)),
		logs.LevelError: NewJSON(new(bytes.Buffer)),
		logs.LevelFatal: NewJSON(new(bytes.Buffer)),
	}), b)
}

func BenchmarkNewText(b *testing.B) { benchHandler(NewText(new(bytes.Buffer), ""), b) }

func BenchmarkNewJSON(b *testing.B) { benchHandler(NewJSON(new(bytes.Buffer)), b) }

func BenchmarkNewTerm(b *testing.B) { benchHandler(NewTerm(new(bytes.Buffer), nil, ""), b) }

func benchHandler(h logs.Handler, b *testing.B) {
	l := logs.New(h)
	l.Options().Enable(logs.LevelError)
	err := l.ERROR()

	b.Run("default", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			err.String("err")
		}
	})

	b.Run("record.with", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			e := err.NewRecord().With("k1", "v1").With("k2", 2).With("k3", localeutil.Phrase("lang"))
			e.String("err")
		}
	})

	b.Run("logger.New", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			e := err.New(map[string]any{"k1": "v1", "k2": 2, "k3": localeutil.Phrase("lang")})
			e.String("err")
		}
	})
}
