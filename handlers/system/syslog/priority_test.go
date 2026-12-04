// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !drawin

package syslog

import (
	"math"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
)

func TestGetSeverityByLevel(t *testing.T) {
	a := assert.New(t, true)

	tests := []struct {
		lv   logs.Level
		want Severity
	}{
		{logs.LevelInfo, SeverityInfo},
		{logs.LevelTrace, SeverityNotice},
		{logs.LevelDebug, SeverityDebug},
		{logs.LevelWarn, SeverityWarning},
		{logs.LevelError, SeverityError},
		{logs.LevelFatal, SeverityCritical},

		{logs.LevelInfo - 1, SeverityUndefined},
		{logs.LevelFatal + 1, SeverityUndefined},
		{logs.Level(math.MinInt8), SeverityUndefined},
		{logs.Level(math.MaxInt8), SeverityUndefined},
	}
	for _, tt := range tests {
		a.Equal(GetSeverityByLevel(tt.lv), tt.want)
	}
}

func TestCalcPriority(t *testing.T) {
	a := assert.New(t, true)

	// PRI = facility<<3 + severity，覆盖两端的边界值。
	tests := []struct {
		severity Severity
		facility Facility
		want     int
	}{
		{SeverityEmergency, FacilityKernel, 0},
		{SeverityEmergency, FacilityLocal7, 23 << 3},
		{SeverityDebug, FacilityKernel, 7},
		{SeverityDebug, FacilityLocal7, 23<<3 + 7},
		{SeverityInfo, FacilityUser, 1<<3 + 6},

		// calcPriority 不校验 severity，负数直接参与位运算。
		{SeverityUndefined, FacilityUser, 1<<3 - 1},
	}
	for _, tt := range tests {
		a.Equal(calcPriority(tt.severity, tt.facility), tt.want)
	}
}
