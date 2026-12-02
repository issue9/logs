// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"encoding"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"testing"

	"github.com/issue9/assert/v6"
)

var (
	testLevel = LevelInfo

	_ encoding.TextMarshaler   = LevelDebug
	_ encoding.TextUnmarshaler = &testLevel
	_ fmt.Stringer             = LevelError
)

func TestIsValidLevel(t *testing.T) {
	a := assert.New(t, false)

	a.False(IsValidLevel(-1)).
		False(IsValidLevel(LevelFatal + 1)).
		True(IsValidLevel(LevelError))
}

func TestParseLevel(t *testing.T) {
	a := assert.New(t, false)

	lv, err := ParseLevel("INFO")
	a.NotError(err).Equal(lv, LevelInfo)

	lv, err = ParseLevel("erro")
	a.NotError(err).Equal(lv, LevelError)

	lv, err = ParseLevel("not-exists")
	a.Error(err).Equal(lv, -1)

	lv, err = ParseLevel(levelStrings[-1])
	a.Error(err).Equal(lv, -1)
}

func TestLevel_UnmarshalText(t *testing.T) {
	a := assert.New(t, false)

	l := LevelWarn
	a.NotError(json.Unmarshal([]byte(`"inFo"`), &l))
	a.Equal(l, LevelInfo)

	l = LevelWarn
	a.Error(json.Unmarshal([]byte(`"not-exists"`), &l))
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
