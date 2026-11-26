// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

import (
	"context"
	"log/slog"
	"runtime"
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

type slogHandler struct {
	l      *Logs
	attrs  []slog.Attr
	prefix string // groups 组成
}

// SLogHandler 将 logs 转换为 [slog.Handler] 接口
//
// 所有的 group 会作为普通 attr 的名称前缀，但是不影响 Level、Message 等字段。
func (logs *Logs) SLogHandler() slog.Handler { return &slogHandler{l: logs} }

func (h *slogHandler) Enabled(ctx context.Context, lv slog.Level) bool {
	return h.l.IsEnable(slog2Logs(lv))
}

func (h *slogHandler) Handle(ctx context.Context, r slog.Record) error {
	rr := h.l.NewRecord()
	if h.l.createdFormat != "" {
		rr.AppendCreated = func(b *Buffer) { b.AppendTime(r.Time, h.l.createdFormat) }
	}
	rr.AppendMessage = func(b *Buffer) { b.AppendString(r.Message) }

	for _, attr := range h.attrs {
		rr.with(attr.Key, attr.Value.Any())
	}
	r.Attrs(func(attr slog.Attr) bool {
		rr.with(h.prefix+attr.Key, attr.Value.Any())
		return true
	})

	if r.PC != 0 {
		f, _ := runtime.CallersFrames([]uintptr{r.PC}).Next()
		rr.AppendLocation = func(b *Buffer) {
			b.AppendString(f.File).AppendBytes(':').AppendInt(int64(f.Line), 10)
		}
	}

	rr.Output(h.l.Logger(slog2Logs(r.Level)))

	return nil
}

func (h *slogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	a := make([]slog.Attr, 0, len(h.attrs)+len(attrs))
	a = append(a, h.attrs...)
	for _, attr := range attrs {
		if h.prefix != "" {
			attr.Key = h.prefix + attr.Key
		}
		a = append(a, attr)
	}

	return &slogHandler{
		l:      h.l,
		attrs:  a,
		prefix: h.prefix,
	}
}

func (h *slogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	return &slogHandler{
		l:      h.l,
		attrs:  h.attrs,
		prefix: h.prefix + name + ".",
	}
}
