// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
)

func TestLogs_WithStd(t *testing.T) {
	a := assert.New(t, false)

	buf := new(bytes.Buffer)
	logs.New(handlers.NewText(buf), logs.WithLocation(true), logs.WithCreated(true), logs.WithStd(true), logs.WithLevels(logs.AllLevels()...))

	slog.Error("error", "a1", "v1")
	a.Contains(buf.String(), "error").Contains(buf.String(), "a1=v1")

	l2 := slog.With("attr1", "val1")
	l2.Warn("warn")
	a.Contains(buf.String(), "warn").Contains(buf.String(), "attr1=val1")

	l3 := l2.WithGroup("g1")
	l3.Warn("group")
	a.Contains(buf.String(), "group attr1=val1")

	l4 := l3.With("attr2", "val2").WithGroup("g2").With("attr3", "val3")
	l4.Info("nested")
	a.Contains(buf.String(), "nested attr1=val1")
	a.Contains(buf.String(), "g1.attr2=val2")
	a.Contains(buf.String(), "g1.g2.attr3=val3")
}

type testSlogValuer struct{}

func (testSlogValuer) LogValue() slog.Value { return slog.StringValue("resolved") }

func TestSLogHandler_GroupAttr(t *testing.T) {
	a := assert.New(t, false)
	buf := new(bytes.Buffer)
	l := logs.New(handlers.NewText(buf), logs.WithLevels(logs.AllLevels()...))
	sl := slog.New(l.SLogHandler())

	// slog.Group 属性按前缀展开，支持嵌套
	sl.Info("msg", slog.Group("grp", "x", 1, slog.Group("sub", "y", "z")))
	a.Contains(buf.String(), "grp.x=1").
		Contains(buf.String(), "grp.sub.y=z")

	// 空名称的 group 直接内联
	buf.Reset()
	sl.Info("msg", slog.Group("", "x", 1))
	a.Contains(buf.String(), "x=1")

	// 空名称的普通属性应被忽略，不能生成 "g.=" 之类的名称
	buf.Reset()
	sl.WithGroup("g").Info("msg", "", "ignored")
	a.NotContains(buf.String(), "ignored").
		NotContains(buf.String(), "g.=")
}

func TestSLogHandler_LogValuer(t *testing.T) {
	a := assert.New(t, false)
	buf := new(bytes.Buffer)
	l := logs.New(handlers.NewText(buf), logs.WithLevels(logs.AllLevels()...))

	slog.New(l.SLogHandler()).Info("msg", "v", testSlogValuer{})
	a.Contains(buf.String(), "v=resolved")
}

func TestSLogHandler_JSON(t *testing.T) {
	a := assert.New(t, false)
	buf := new(bytes.Buffer)
	l := logs.New(handlers.NewJSON(buf), logs.WithLevels(logs.AllLevels()...))

	slog.New(l.SLogHandler()).Info("msg",
		"v", testSlogValuer{},
		slog.Group("grp", "x", 1),
	)

	a.Contains(buf.String(), `"v":"resolved"`).
		Contains(buf.String(), `"grp.x":1`).
		NotContains(buf.String(), "Err(")
}
