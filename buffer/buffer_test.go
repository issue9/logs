// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package buffer

import (
	"io"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"golang.org/x/xerrors"
)

var (
	_ xerrors.Printer = (*Buffer)(nil)
	_ io.Writer       = (*Buffer)(nil)
)

func TestBuffer_AppendValues(t *testing.T) {
	a := assert.New(t, false)
	b := New(false)
	defer b.Free()

	b.AppendString("text").
		AppendBytes(':').
		AppendFloat(1.25, 'f', 2, 64).
		AppendBytes(':').
		AppendInt(-42, 10).
		AppendBytes(':').
		AppendUint(255, 16).
		AppendBytes(':').
		AppendTime(time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC), time.RFC3339)

	const want = "text:1.25:-42:ff:2024-01-02T03:04:05Z"
	a.Equal(string(b.Bytes()), want).
		Equal(b.Len(), len(want))
}

func TestBuffer_WriteAndFormatting(t *testing.T) {
	a := assert.New(t, false)
	b := New(false)
	defer b.Free()

	n, err := b.Write([]byte("write"))
	a.NotError(err).Equal(n, len("write"))

	b.Append("|").Append("append", 1).Appendf("|%s:%d", "x", 2).Appendln("|", 3)
	b.Print("|", 4)
	b.Printf("|%d", 5)
	b.Println("|", 6)

	const want = "write|append1|x:2| 3\n|4|5| 6\n"
	a.Equal(string(b.Bytes()), want)
}

func TestBuffer_AppendBufferFuncModify(t *testing.T) {
	a := assert.New(t, false)
	b := New(false)
	defer b.Free()
	other := New(false)
	defer other.Free()

	other.AppendString("child")
	b.AppendString("parent").
		AppendBuffer(other).
		AppendFunc(func(b *Buffer) { b.AppendString("-callback") }).
		Modify(func(data []byte) []byte { return append(data, '!') })

	const want = "parentchild-callback!"
	a.Equal(string(b.Bytes()), want)
}

func TestBuffer_Reset(t *testing.T) {
	a := assert.New(t, false)
	b := New(true)
	defer b.Free()

	b.AppendString("discarded")
	a.Equal(b.Reset(false), b).
		False(b.Detail()).
		Equal(b.Len(), 0)

	b.AppendString("reused")
	a.Equal(string(b.Bytes()), "reused")
}
