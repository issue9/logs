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
