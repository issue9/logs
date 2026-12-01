// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package writers

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/issue9/localeutil"
)

const filenameTimeLayout = "2006-01-02T15-04-05Z07-00"

type rotate struct {
	dir    string // 文件的保存目录
	size   int64  // 每个文件的最大尺寸
	prefix string
	ext    string

	// 上一次创建文件的时间戳部分及其序号，同一秒内轮转时直接从下一个序号开始探测，避免从头遍历。
	lastBase  string
	lastIndex int

	// 以下的内容由 writeMux 守护

	writeMux sync.Mutex
	w        *os.File // 当前正在写的文件
	wSize    int64    // 当前正在写的文件大小
	closed   bool
}

// NewRotate 声明按大小进行文件分割的对象
//
// prefix 为生成文件名的前缀，文件名后接创建时间戳和 ext。
// 时间戳使用精确到秒的跨平台格式；同一秒内发生重名时会追加序号。
// ext 为扩展名，可以带或不带开头的点。
// dir 为文件保存的目录，若不存在会尝试创建。
// size 为每个文件的最大尺寸，单位为 byte，并不能百分百保证文件的大小不超过 size。
//
//	import "log"
//	// 每个文件以 100M 大小进行分割，以日期名作为文件名保存在 /var/log 下。
//	f,_ := NewRotate("debug-", ".log", "/var/log", 100*1024*1024)
//	l := log.NewRotate(f, "DEBUG", log.LstdFlags)
func NewRotate(prefix, ext, dir string, size int64) (io.WriteCloser, error) {
	if size < 0 {
		panic("参数 size 不能小于 0")
	}
	if strings.ContainsAny(prefix, `/\`) {
		return nil, localeutil.Error("prefix 不能包含路径分隔符 / 或 \\")
	}
	if strings.ContainsAny(ext, `/\`) {
		return nil, localeutil.Error("ext 不能包含路径分隔符 / 或 \\")
	}
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}

	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	stat, err := os.Stat(dir)
	if err == nil {
		if !stat.IsDir() {
			return nil, localeutil.Error("%s is not dir", dir)
		}
	} else if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil { // 尝试创建目录
			return nil, err
		}
	} else {
		return nil, err
	}

	return &rotate{
		dir:    dir,
		prefix: prefix,
		ext:    ext,
		size:   size,
	}, nil
}

// 打开一个日志文件
func (r *rotate) open() error {
	if r.w != nil {
		if err := r.w.Close(); err != nil {
			return err
		}
		r.w = nil
	}
	return r.createFile(time.Now())
}

func (r *rotate) createFile(createdAt time.Time) error {
	base := r.prefix + createdAt.Format(filenameTimeLayout)

	// 同一秒内轮转时，前 lastIndex+1 个文件都是自己创建的，直接从下一个序号开始，避免逐个探测已存在的文件。
	start := 0
	if base == r.lastBase {
		start = r.lastIndex + 1
	}

	for index := start; ; index++ {
		name := base
		if index > 0 {
			name += "-" + strconv.Itoa(index)
		}

		path := filepath.Join(r.dir, name+r.ext)
		w, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, os.ModePerm)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}

		r.w = w
		r.wSize = 0
		r.lastBase = base
		r.lastIndex = index
		return nil
	}
}

func (r *rotate) Write(buf []byte) (int, error) {
	r.writeMux.Lock()
	defer r.writeMux.Unlock()

	if r.closed {
		return 0, localeutil.Error("Closed")
	}

	if (r.wSize >= r.size) || r.w == nil {
		if err := r.open(); err != nil {
			return 0, err
		}
	}

	size, err := r.w.Write(buf)
	if err != nil {
		return 0, err
	}

	r.wSize += int64(size)

	return size, nil
}

func (r *rotate) Close() error {
	r.writeMux.Lock()
	defer r.writeMux.Unlock()

	r.closed = true

	if r.w == nil {
		return nil
	}

	defer func() { r.w = nil }()
	return r.w.Close()
}
