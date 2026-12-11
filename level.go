// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"strings"

	"github.com/issue9/localeutil"
)

type Level int8

// 目前支持的日志类型
const (
	LevelInfo Level = iota
	LevelTrace
	LevelDebug
	LevelWarn
	LevelError
	LevelFatal
)

var levelStrings = map[Level]string{
	LevelInfo:  "INFO",
	LevelTrace: "TRAC",
	LevelDebug: "DBUG",
	LevelWarn:  "WARN",
	LevelError: "ERRO",
	LevelFatal: "FATL",
}

func AllLevels() []Level {
	return []Level{LevelInfo, LevelWarn, LevelTrace, LevelFatal, LevelError, LevelDebug}
}

func IsValidLevel(l Level) bool { return l >= LevelInfo && l <= LevelFatal }

func (l Level) String() string { return levelStrings[l] }

func (l Level) MarshalText() ([]byte, error) { return []byte(l.String()), nil }

func (l *Level) UnmarshalText(data []byte) error {
	lv, err := ParseLevel(string(data))
	if err != nil {
		return err
	}
	*l = lv
	return nil
}

func ParseLevel(s string) (Level, error) {
	lower := strings.ToUpper(s)
	for level, name := range levelStrings {
		if lower == name {
			return level, nil
		}
	}

	return -1, localeutil.Error("invalid level %s", s)
}

func levels2Uint32(levels []Level) uint32 {
	var ret uint32
	for _, l := range levels {
		if IsValidLevel(l) {
			ret |= 1 << l
		}
	}
	return ret
}
