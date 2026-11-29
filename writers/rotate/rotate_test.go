// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package rotate

import (
	"io"
	"os"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/issue9/assert/v6"
)

var _ io.WriteCloser = &rotate{}

func TestNew(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := assert.New(t, false)
		dir := t.TempDir()

		w, err := New("01-02-%i", dir, 100)
		a.NotError(err).NotNil(w)
		a.Equal(w.(*rotate).size, 100)

		loop := 100
		for range loop {
			// 加个延时，否则全部到一个文件中
			synctest.Sleep(60 * time.Millisecond)

			size, err := w.Write([]byte("1024\n"))
			a.NotEqual(size, 0).NotError(err)
		}

		files, err := os.ReadDir(dir)
		a.NotError(err)
		a.Equal(len(files), int64(loop*len("1024\n"))/w.(*rotate).size)
	})
}

func TestRotate(t *testing.T) {
	a := assert.New(t, false)
	dir := t.TempDir()

	w, err := New("rotate-%i", dir, 10)
	a.NotError(err).NotNil(w)
	defer w.Close()

	const (
		records = 5
		record  = "abc\n"
	)
	for range records {
		n, err := w.Write([]byte(record))
		a.NotError(err).Equal(n, len(record))
	}

	// 数据应该发生分割，且所有内容都落在 dir 下。
	files, err := os.ReadDir(dir)
	a.NotError(err).True(len(files) > 1)

	var total int64
	for _, f := range files {
		info, err := f.Info()
		a.NotError(err)
		total += info.Size()
	}
	a.Equal(total, int64(records*len(record)))
}

func TestWriteAfterClose(t *testing.T) {
	a := assert.New(t, false)
	dir := t.TempDir()

	w, err := New("closed-%i", dir, 1024)
	a.NotError(err).NotNil(w)

	_, err = w.Write([]byte("abc"))
	a.NotError(err)
	a.NotError(w.Close())

	// 关闭之后不应再写入任何内容。
	_, err = w.Write([]byte("def"))
	a.Error(err)

	files, err := os.ReadDir(dir)
	a.NotError(err).Equal(len(files), 1)

	info, err := files[0].Info()
	a.NotError(err).Equal(info.Size(), int64(len("abc")))
}

func TestConcurrentWrite(t *testing.T) {
	a := assert.New(t, false)
	dir := t.TempDir()

	w, err := New("concurrent-%i", dir, 1024)
	a.NotError(err).NotNil(w)
	defer w.Close()

	const (
		goroutines = 8
		perRoutine = 100
		record     = "0123456789\n"
	)

	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range perRoutine {
				n, err := w.Write([]byte(record))
				if err != nil {
					t.Errorf("Write: %v", err)
					return
				}
				if n != len(record) {
					t.Errorf("Write 返回值 %d != %d", n, len(record))
					return
				}
			}
		})
	}
	wg.Wait()

	files, err := os.ReadDir(dir)
	a.NotError(err)

	var total int64
	for _, f := range files {
		info, err := f.Info()
		a.NotError(err)
		total += info.Size()
	}
	a.Equal(total, int64(goroutines*perRoutine*len(record)))
}

func TestNewWithFileAsDir(t *testing.T) {
	a := assert.New(t, false)
	path := t.TempDir() + "/not-a-directory"
	a.NotError(os.WriteFile(path, []byte("test"), os.ModePerm))

	w, err := New("01-02-%i", path, 100)
	a.Nil(w).Error(err)
}
