// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

// Package locales 提供了本地化的内容
package locales

import "embed"

//go:embed *.yaml
var Locales embed.FS
