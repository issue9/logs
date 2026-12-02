// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package handlers

import "github.com/issue9/logs/v8"

type nopHandler struct{}

var nop = &nopHandler{}

func NewNop() logs.Handler                                           { return nop }
func (h *nopHandler) Handle(*logs.Record) error                      { return nil }
func (h *nopHandler) Free()                                          {}
func (h *nopHandler) New(bool, logs.Level, []logs.Attr) logs.Handler { return h }
