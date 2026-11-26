// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/issue9/assert/v6"
)

func TestLogs_WithStd(t *testing.T) {
	a := assert.New(t, false)

	buf := new(bytes.Buffer)
	New(NewTextHandler(buf), WithLocation(true), WithCreated(MilliLayout), WithStd())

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

func TestSlogLevel(t *testing.T) {
	a := assert.New(t, false)

	a.Equal(slog2Logs(slog.LevelDebug-1), LevelDebug).
		Equal(slog2Logs(slog.LevelDebug), LevelDebug).
		Equal(slog2Logs(slog.LevelInfo-1), LevelDebug).
		Equal(slog2Logs(slog.LevelInfo), LevelInfo).
		Equal(slog2Logs(slog.LevelInfo+1), LevelTrace).
		Equal(slog2Logs(slog.LevelInfo+2), LevelTrace).
		Equal(slog2Logs(slog.LevelWarn), LevelWarn).
		Equal(slog2Logs(slog.LevelWarn+1), LevelWarn).
		Equal(slog2Logs(slog.LevelError), LevelError).
		Equal(slog2Logs(slog.LevelError+1), LevelFatal).
		Equal(slog2Logs(slog.LevelError+10), LevelFatal)
}
