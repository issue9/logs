// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package internal

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// GetAppName 获取应用的名称部分
func GetAppName() string {
	source, err := os.Executable()
	if err != nil {
		panic(err)
	}

	source = filepath.Base(source)
	ext := path.Ext(source)
	return strings.TrimSuffix(source, ext)

}
