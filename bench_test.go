// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
)

func BenchmarkLogs_New(b *testing.B) {
	b.Run("NOP", func(b *testing.B) { benchmarkLogs_New(b, handlers.NewNop()) })
	b.Run("JSON", func(b *testing.B) { benchmarkLogs_New(b, handlers.NewJSON(&bytes.Buffer{})) })
	b.Run("Text", func(b *testing.B) { benchmarkLogs_New(b, handlers.NewText(&bytes.Buffer{}, "")) })
	b.Run("Term", func(b *testing.B) { benchmarkLogs_New(b, handlers.NewTerm(&bytes.Buffer{}, nil, "")) })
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

func BenchmarkOptions_IsEnabled(b *testing.B) {
	a := assert.New(b, false)
	buf := new(bytes.Buffer)
	opt := logs.New(handlers.NewText(buf, "")).Options()
	a.NotNil(opt)

	b.Run("enable", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			opt.Enable(logs.AllLevels()...)
		}
	})

	b.Run("isEnable", func(b *testing.B) {
		b.ReportAllocs()
		var rslt bool
		for b.Loop() {
			rslt = opt.IsEnable(logs.LevelDebug)
		}
		a.True(rslt)
	})
}

func BenchmarkLogger_NewRecord(b *testing.B) {
	a := assert.New(b, false)
	buf := new(bytes.Buffer)
	l := logs.New(handlers.NewText(buf, ""))
	a.NotNil(l)
	l.Options().Enable(logs.LevelError)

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
	l := logs.New(handlers.NewText(buf, ""))
	a.NotNil(l)
	l.Options().Enable(logs.LevelError)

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
