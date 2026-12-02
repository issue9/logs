// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package writers

import "io"

var _ io.WriteCloser = &eventlogWriter{}
