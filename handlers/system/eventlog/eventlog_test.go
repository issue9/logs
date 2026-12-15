// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build windows

package eventlog

import "github.com/issue9/logs/v8"

var _ logs.Handler = &eventlogHandler{}
