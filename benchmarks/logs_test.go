// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package benchmarks

import (
	"time"

	"github.com/issue9/logs/v8/handlers"
)

func fakeAttrsMap() map[string]any {
	return map[string]any{
		"int":     _tenInts[0],
		"ints":    _tenInts,
		"string":  _tenStrings[0],
		"strings": _tenStrings,
		"time":    _tenTimes[0],
		"times":   _tenTimes,
		"user1":   _oneUser,
		"user2":   _oneUser,
		"user3":   nil,
		"users":   _tenUsers,
		"errors":  errExample,
	}
}

var (
	_ handlers.JSONAppender = &user{}
	_ handlers.JSONAppender = users{}
)

func (u *user) AppendJSON(dest []byte, _ func([]byte, any) ([]byte, error)) ([]byte, error) {
	dest = append(dest, '{')

	dest = append(dest, "name"...)
	dest = append(dest, ':')
	dest = append(dest, u.Name...)
	dest = append(dest, ',')

	dest = append(dest, "email"...)
	dest = append(dest, ':')
	dest = append(dest, u.Email...)
	dest = append(dest, ',')

	dest = append(dest, "created_at"...)
	dest = append(dest, ':')
	dest = u.CreatedAt.AppendFormat(dest, time.RFC3339)

	dest = append(dest, '}')

	return dest, nil
}

func (uu users) AppendJSON(dest []byte, appendVal func([]byte, any) ([]byte, error)) (bs []byte, err error) {
	dest = append(dest, '[')

	for idx, u := range uu {
		if idx > 0 {
			dest = append(dest, ',')
		}
		if dest, err = u.AppendJSON(dest, appendVal); err != nil {
			return dest, err
		}
	}

	return append(dest, ']'), nil
}
