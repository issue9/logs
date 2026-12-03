// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build !windows && !plan9 && !js

package syslog

import "github.com/issue9/logs/v8"

// Severity 消息的重要程度
//
// 与 [logs.Level] 对应
type Severity = int

// Facility 消息的分类
type Facility = int

const (
	SeverityEmergency Severity = iota
	SeverityAlert
	SeverityCritical
	SeverityError
	SeverityWarning
	SeverityNotice
	SeverityInfo
	SeverityDebug

	severityUndefined = -1
)

// https://www.rfc-editor.org/info/rfc5424/#section-6.2.1
const (
	FacilityKernel Facility = iota
	FacilityUser
	FacilityMail
	FacilityDaemon
	FacilityAuth1
	FacilitySysLog
	FacilityLPR
	FacilityNews
	FacilityUUCP
	FacilityCRON1
	FacilityAuth2
	FacilityFTP
	FacilityNTP
	FacilityLogAudit
	FacilityLogAlert
	FacilityCRON2
	FacilityLocal0
	FacilityLocal1
	FacilityLocal2
	FacilityLocal3
	FacilityLocal4
	FacilityLocal5
	FacilityLocal6
	FacilityLocal7
)

// GetSeverityByLevel 返回 lv 对应的 syslog 严重程度
//
// 注意：不能使用 map 遍历，LevelError 会对应多个优先级，
// map 的遍历顺序是随机的，会导致结果不稳定。
func GetSeverityByLevel(lv logs.Level) Severity {
	switch lv {
	case logs.LevelFatal:
		return SeverityCritical
	case logs.LevelError:
		return SeverityError
	case logs.LevelWarn:
		return SeverityWarning
	case logs.LevelTrace:
		return SeverityNotice
	case logs.LevelInfo:
		return SeverityInfo
	case logs.LevelDebug:
		return SeverityDebug
	default:
		return severityUndefined
	}
}

func calcPriority(s Severity, f Facility) int { return f<<3 + s }
