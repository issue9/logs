// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package writers

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
)

var _ io.WriteCloser = &rotate{}

func TestNewRotate(t *testing.T) {
	a := assert.New(t, false)
	dir := t.TempDir()

	w, err := NewRotate("logs-", "log", dir, 100)
	a.NotError(err).NotNil(w)
	a.Equal(w.(*rotate).size, 100)

	const (
		loop   = 100
		record = "1024\n"
	)
	for range loop {
		n, err := w.Write([]byte(record))
		a.NotError(err).Equal(n, len(record))
	}
	a.NotError(w.Close())

	files, err := os.ReadDir(dir)
	a.NotError(err).True(len(files) > 1)

	var total int64
	timestampLength := len(time.Now().Format(filenameTimeLayout))
	for _, file := range files {
		name := file.Name()
		a.True(strings.HasPrefix(name, "logs-")).True(strings.HasSuffix(name, ".log"))

		stampEnd := len("logs-") + timestampLength
		a.True(len(name) >= stampEnd+len(".log"))
		if len(name) < stampEnd+len(".log") {
			continue
		}
		_, err := time.Parse(filenameTimeLayout, name[len("logs-"):stampEnd])
		a.NotError(err)
		collisionSuffix := strings.TrimSuffix(name[stampEnd:], ".log")
		if collisionSuffix != "" {
			a.True(strings.HasPrefix(collisionSuffix, "-") && len(collisionSuffix) > 1)
			_, err := strconv.Atoi(strings.TrimPrefix(collisionSuffix, "-"))
			a.NotError(err)
		}

		info, err := file.Info()
		a.NotError(err)
		total += info.Size()
	}
	a.Equal(total, int64(loop*len(record)))
}

func TestCreateFileCollision(t *testing.T) {
	a := assert.New(t, false)
	dir := t.TempDir()
	createdAt := time.Date(2026, time.December, 1, 14, 30, 0, 0, time.FixedZone("test", 8*60*60))
	stamp := createdAt.Format(filenameTimeLayout)
	baseName := "rotate-" + stamp + ".log"
	a.NotError(os.WriteFile(filepath.Join(dir, baseName), nil, 0o600))

	r := &rotate{dir: dir, prefix: "rotate-", ext: ".log"}
	a.NotError(r.createFile(createdAt))
	defer r.Close()

	expectedName := "rotate-" + stamp + "-1.log"
	a.Equal(filepath.Base(r.w.Name()), expectedName)
}

func TestWriteAfterClose(t *testing.T) {
	a := assert.New(t, false)
	dir := t.TempDir()

	w, err := NewRotate("closed-", ".log", dir, 1024)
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

	w, err := NewRotate("concurrent-", ".log", dir, 1024)
	a.NotError(err).NotNil(w)
	lw := Lock(w) // 模拟作为 Handler 参数时被包装

	const (
		goroutines = 8
		perRoutine = 100
		record     = "0123456789\n"
	)

	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range perRoutine {
				n, err := lw.Write([]byte(record))
				a.NotError(err).Length(record, n)
			}
		})
	}
	wg.Wait()

	a.NotError(w.Close()) // 不能 defer 关闭，否则 windows 下 size 可能尚未更新。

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

	w, err := NewRotate("01-02-", ".log", path, 100)
	a.Nil(w).Error(err)
}
