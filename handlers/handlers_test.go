// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import (
	"encoding/json/jsontext"
	"errors"
)

type (
	marshalObject    string
	marshalErrObject string
)

var (
	_ TextAppender = marshalObject("")
	_ JSONAppender = marshalObject("")
)

func (o marshalObject) AppendText(dest []byte, _ func([]byte, any) []byte) []byte {
	return append(dest, string(o)...)
}

func (o marshalObject) AppendJSON(dest []byte, _ func([]byte, any) ([]byte, error)) ([]byte, error) {
	return jsontext.AppendQuote(dest, string(o))
}

func (o marshalErrObject) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal json error")
}
