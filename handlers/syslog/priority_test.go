// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js && !darwin

package syslog

import (
	"math"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/logs/v8"
)

const severityUndefined = -1 // 表示无效的 Severity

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

		{logs.LevelInfo - 1, severityUndefined},
		{logs.LevelFatal + 1, severityUndefined},
		{logs.Level(math.MinInt8), severityUndefined},
		{logs.Level(math.MaxInt8), severityUndefined},
	}
	for _, tt := range tests {
		if tt.want == severityUndefined {
			a.PanicString(func() {
				GetSeverityByLevel(tt.lv)
			}, "无效的参数 lv")
		} else {
			a.Equal(GetSeverityByLevel(tt.lv), tt.want)
		}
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
		{severityUndefined, FacilityUser, 1<<3 - 1},
	}
	for _, tt := range tests {
		a.Equal(calcPriority(tt.severity, tt.facility), tt.want)
	}
}
