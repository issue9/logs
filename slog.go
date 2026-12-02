// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"context"
	"log/slog"
	"runtime"

	"github.com/issue9/logs/v8/buffer"
)

func slog2Logs(lv slog.Level) Level {
	switch {
	case lv < slog.LevelDebug:
		return LevelDebug
	case lv < slog.LevelInfo:
		return LevelDebug
	case lv == slog.LevelInfo:
		return LevelInfo
	case lv == slog.LevelInfo+1:
		return LevelTrace
	case lv < slog.LevelWarn:
		return LevelTrace
	case lv < slog.LevelError:
		return LevelWarn
	case lv == slog.LevelError:
		return LevelError
	default:
		return LevelFatal
	}
}

// slogAttr 保存通过 [slog.Handler.WithAttrs] 添加的属性。
//
// prefix 为添加该属性时的 group 前缀（以 . 结尾或为空），key 不包含前缀，
// 输出时才与 prefix 拼接，以此保证 group 之前的属性不会被后续的 group 影响。
type slogAttr struct {
	prefix string
	key    string
	val    slog.Value
}

type slogHandler struct {
	logs   *Logs
	attrs  []slogAttr
	prefix string // groups 组成，以 . 结尾
}

// SLogHandler 将 logs 转换为 [slog.Handler] 接口
//
// 所有的 group 会作为普通 attr 的名称前缀，但是不影响 Level、Message 等字段。
func (logs *Logs) SLogHandler() slog.Handler { return &slogHandler{logs: logs} }

func (h *slogHandler) Enabled(ctx context.Context, lv slog.Level) bool {
	return h.logs.Options().IsEnable(slog2Logs(lv))
}

func (h *slogHandler) Handle(ctx context.Context, r slog.Record) error {
	l := h.logs.Logger(slog2Logs(r.Level))

	rr := l.NewRecord()
	if h.logs.Options().CreatedFormat() != "" {
		rr.AppendCreated = func(b *buffer.Buffer) { b.AppendTime(r.Time, h.logs.Options().CreatedFormat()) }
	}
	rr.AppendMessage = func(b *buffer.Buffer) { b.AppendString(r.Message) }

	for _, attr := range h.attrs {
		appendSlogAttr(rr, attr.prefix, attr.key, attr.val)
	}
	r.Attrs(func(attr slog.Attr) bool {
		appendSlogAttr(rr, h.prefix, attr.Key, attr.Value)
		return true
	})

	if r.PC != 0 {
		f, _ := runtime.CallersFrames([]uintptr{r.PC}).Next()
		rr.AppendLocation = func(b *buffer.Buffer) {
			b.AppendString(f.File).AppendBytes(':').AppendInt(int64(f.Line), 10)
		}
	}

	rr.output()

	return nil
}

// appendSlogAttr 将 key/val 作为属性添加到 r。
//
// prefix 为 group 前缀，以 . 结尾或为空；如果 val 是 group，
// 则 key 会作为子属性的前缀继续递归展开。
func appendSlogAttr(r *Record, prefix, key string, val slog.Value) {
	val = val.Resolve()

	if val.Kind() == slog.KindGroup {
		if key != "" {
			prefix += key + "."
		}
		for _, attr := range val.Group() {
			appendSlogAttr(r, prefix, attr.Key, attr.Value)
		}
		return
	}

	if key == "" { // slog 规范：无名称且非 group 的属性应被忽略
		return
	}
	r.With(prefix+key, val.Any())
}

func (h *slogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}

	a := make([]slogAttr, 0, len(h.attrs)+len(attrs))
	a = append(a, h.attrs...)
	for _, attr := range attrs {
		a = append(a, slogAttr{prefix: h.prefix, key: attr.Key, val: attr.Value})
	}

	return &slogHandler{
		logs:   h.logs,
		attrs:  a,
		prefix: h.prefix,
	}
}

func (h *slogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	return &slogHandler{
		logs:   h.logs,
		attrs:  h.attrs,
		prefix: h.prefix + name + ".",
	}
}
