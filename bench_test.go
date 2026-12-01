// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"bytes"
	"errors"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/localeutil"
)

func BenchmarkLogs_New(b *testing.B) {
	b.Run("NOP", func(b *testing.B) { benchmarkLogs_New(b, NewNopHandler()) })
	b.Run("JSON", func(b *testing.B) { benchmarkLogs_New(b, NewJSONHandler(&bytes.Buffer{})) })
	b.Run("Text", func(b *testing.B) { benchmarkLogs_New(b, NewTextHandler(&bytes.Buffer{})) })
	b.Run("Term", func(b *testing.B) { benchmarkLogs_New(b, NewTermHandler(&bytes.Buffer{}, nil)) })
}

func benchmarkLogs_New(b *testing.B, h Handler) {
	a := assert.New(b, false)
	l := New(h)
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

func BenchmarkOptions_IsEnabled(b *testing.B) {
	a := assert.New(b, false)
	buf := new(bytes.Buffer)
	opt := New(NewTextHandler(buf)).Options()
	a.NotNil(opt)

	b.Run("enable", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			opt.Enable(AllLevels()...)
		}
	})

	b.Run("isEnable", func(b *testing.B) {
		b.ReportAllocs()
		var rslt bool
		for b.Loop() {
			rslt = opt.IsEnable(LevelDebug)
		}
		a.True(rslt)
	})
}

func BenchmarkTextHandler(b *testing.B) { benchHandler(NewTextHandler(new(bytes.Buffer)), b) }

func BenchmarkJSONHandler(b *testing.B) { benchHandler(NewJSONHandler(new(bytes.Buffer)), b) }

func BenchmarkTermHandler(b *testing.B) { benchHandler(NewTermHandler(new(bytes.Buffer), nil), b) }

func benchHandler(h Handler, b *testing.B) {
	l := New(h)
	l.Options().Enable(LevelError)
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
			e.free()
		}
	})
}

func BenchmarkLogger_NewRecord(b *testing.B) {
	a := assert.New(b, false)
	buf := new(bytes.Buffer)
	l := New(NewTextHandler(buf))
	a.NotNil(l)
	l.Options().Enable(LevelError)

	err := l.ERROR()
	e := errors.New("err")

	b.Run("print", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			err.NewRecord().With("k1", "v1").Print(e)
		}
	})

	b.Run("printf", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			err.NewRecord().With("k1", "v1").Printf("%v", e)
		}
	})

	b.Run("error", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			err.NewRecord().With("k1", "v1").Error(e)
		}
	})

	b.Run("string", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			err.NewRecord().With("k1", "v1").String("err")
		}
	})

	b.Run("disabled", func(b *testing.B) {
		info := l.INFO()
		b.ReportAllocs()
		for b.Loop() {
			info.NewRecord().With("k1", "v1").String("err")
		}
	})
}

func BenchmarkLogger_LogLogger(b *testing.B) {
	a := assert.New(b, false)
	buf := new(bytes.Buffer)
	l := New(NewTextHandler(buf))
	a.NotNil(l)
	l.Options().Enable(LevelError)

	b.Run("enable", func(b *testing.B) {
		b.ReportAllocs()
		err := l.ERROR()
		for b.Loop() {
			err.LogLogger().Printf("std log")
		}
	})

	b.Run("disable", func(b *testing.B) {
		info := l.INFO()
		b.ReportAllocs()
		for b.Loop() {
			info.LogLogger().Printf("std log")
		}
	})
}
