// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package buffer

import (
	"errors"
	"strings"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/localeutil"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/xerrors"
)

type formatterErr struct {
	msg  string
	next error
}

func (e *formatterErr) Error() string { return e.msg }

func (e *formatterErr) FormatError(p xerrors.Printer) error {
	p.Print(e.msg)
	return e.next
}

// stringerErr 同时实现 error 和 localeutil.Stringer，但不实现 xerrors.Formatter。
type stringerErr struct {
	err    string
	locale string
}

func (e *stringerErr) Error() string { return e.err }

func (e *stringerErr) LocaleString(p *localeutil.Printer) string {
	if p == nil {
		return e.err // 与 localeutil 的约定一致：p 为 nil 时返回可读值
	}
	return e.locale
}

// detailErr 根据 Printer.Detail() 决定是否输出附加信息，用于验证 detail 是否被透传。
type detailErr struct{}

func (e *detailErr) Error() string { return "detail" }

func (e *detailErr) FormatError(p xerrors.Printer) error {
	p.Print("main")
	if p.Detail() {
		p.Print(" + detail")
	}
	return nil
}

func TestBuffer_AppendError(t *testing.T) {
	printer := message.NewPrinter(language.SimplifiedChinese, message.Catalog(message.DefaultCatalog))

	tests := []struct {
		name string
		p    *localeutil.Printer
		err  xerrors.Formatter
		want string
	}{
		{
			name: "formatter without next",
			err:  &formatterErr{msg: "root"},
			want: "root",
		},
		{
			name: "formatter chain ends with plain error",
			err: &formatterErr{msg: "outer: ", next: &formatterErr{
				msg:  "middle: ",
				next: errors.New("inner"), // default 分支
			}},
			want: "outer: middle: inner",
		},
		{
			name: "stringer with nil printer",
			err: &formatterErr{msg: "outer: ", next: &stringerErr{
				err:    "fallback",
				locale: "本地化",
			}},
			want: "outer: fallback",
		},
		{
			name: "stringer with printer",
			p:    printer,
			err: &formatterErr{msg: "outer: ", next: &stringerErr{
				err:    "fallback",
				locale: "本地化",
			}},
			want: "outer: 本地化",
		},
		{
			// xerrors.Errorf 会把结尾的 ": %w" 从 msg 中剥离，分隔符本应由
			// FormatError 的标准调用方补上；AppendError 直接拼接，故输出无 ": "。
			name: "real xerrors chain",
			err: xerrors.Errorf("l1: %w",
				xerrors.Errorf("l2: %w", errors.New("l3")),
			).(xerrors.Formatter),
			want: "l1l2l3",
		},
		{
			name: "real xerrors without wrap",
			err:  xerrors.Errorf("only").(xerrors.Formatter),
			want: "only",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t, false)
			b := New(false)
			defer b.Free()

			ret := b.AppendError(tt.p, tt.err)
			a.True(ret == b).
				Equal(string(b.Bytes()), tt.want).
				Equal(b.Len(), len(tt.want))
		})
	}
}

func TestBuffer_AppendError_Append(t *testing.T) {
	a := assert.New(t, false)
	b := New(false)
	defer b.Free()

	b.AppendString("prefix:").AppendError(nil, &formatterErr{msg: "err"})
	a.Equal(string(b.Bytes()), "prefix:err")
}

func TestBuffer_AppendError_Detail(t *testing.T) {
	a := assert.New(t, false)

	b := New(false)
	b.AppendError(nil, &detailErr{})
	a.Equal(string(b.Bytes()), "main")
	b.Free()

	b = New(true)
	b.AppendError(nil, &detailErr{})
	a.Equal(string(b.Bytes()), "main + detail")
	b.Free()

	// detail 为 true 时，xerrors 会输出调用位置信息
	b = New(true)
	b.AppendError(nil, xerrors.Errorf("boom").(xerrors.Formatter))
	a.True(strings.Contains(string(b.Bytes()), "boom")).
		True(strings.Contains(string(b.Bytes()), "append_test.go"))
	b.Free()
}
