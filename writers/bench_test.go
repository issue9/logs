// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package writers

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func BenchmarkCreateFile(b *testing.B) {
	for _, n := range []int{1, 10, 100, 500} {
		b.Run(fmt.Sprintf("existing=%d", n), func(b *testing.B) { benchmarkCreateFileN(b, n) })
	}
}

// 模拟同一秒内产生 N 个轮转文件时，createFile 的探测开销。
// 预热一次让 lastBase/lastIndex 缓存生效，后续轮转直接从下一个序号开始。
func benchmarkCreateFileN(b *testing.B, existing int) {
	dir := b.TempDir()
	createdAt := time.Date(2026, 12, 1, 14, 30, 0, 0, time.UTC)
	for i := range existing {
		name := "logs-" + createdAt.Format(filenameTimeLayout)
		if i > 0 {
			name += "-" + fmt.Sprint(i)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".log"), nil, 0o644); err != nil {
			b.Fatal(err)
		}
	}
	r := &rotate{dir: dir, prefix: "logs-", ext: ".log"}

	// 预热：建立 lastBase/lastIndex 缓存，使计时部分反映稳态轮转开销。
	if err := r.createFile(createdAt); err != nil {
		b.Fatal(err)
	}
	r.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if err := r.createFile(createdAt); err != nil {
			b.Fatal(err)
		}
		r.Close()
	}
}
