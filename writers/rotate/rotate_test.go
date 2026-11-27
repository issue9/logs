// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package rotate

import (
	"io"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/issue9/assert/v6"
)

var _ io.WriteCloser = &rotate{}

func TestNew(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := assert.New(t, false)

		a.NotError(os.RemoveAll("./testdata"))
		w, err := New("01-02-%i", "./testdata", 100)
		a.NotError(err).NotNil(w)
		a.Equal(w.(*rotate).size, 100)

		loop := 100
		for range loop {
			// 加个延时，否则全部到一个文件中
			synctest.Sleep(60 * time.Millisecond)

			size, err := w.Write([]byte("1024\n"))
			a.NotEqual(size, 0).NotError(err)
		}

		files, err := os.ReadDir(w.(*rotate).dir)
		a.NotError(err)
		a.Equal(len(files), int64(loop*len("1024\n"))/w.(*rotate).size)
	})
}

func TestNewWithFileAsDir(t *testing.T) {
	a := assert.New(t, false)
	path := t.TempDir() + "/not-a-directory"
	a.NotError(os.WriteFile(path, []byte("test"), os.ModePerm))

	w, err := New("01-02-%i", path, 100)
	a.Nil(w).ErrorString(err, "日志目录不是目录")
}
