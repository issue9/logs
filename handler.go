// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

// Handler 日志后端的处理接口
type Handler interface {
	// Handle 将 [Record] 写入日志
	//
	// [Record] 中各个字段的名称由处理器自行决定；
	// 此方法的返回错误会由 [WithErrorHandler] 指定的方法统一处理。
	//
	// NOTE: 此方法应该保证输出内容与其它内容不在同一行上。
	// 比如添加换行符等，当然对接的日志系统本身会添加换行则不需要额外添加。
	Handle(r *Record, l *Logger) error

	// Prepare 对一些固定内容进行预处理
	//
	// 以 l 作为查找依据将 lv 和 attrs 进行预处理。
	// 在 [Handler.Handle] 中可以根据给定的 l 查找这些预处理的数据并使用，
	Prepare(l *Logger, lv Level, attrs []Attr)

	// ReleasePrepare 释放由 [Handler.Prepare] 预处理的数据
	ReleasePrepare(l *Logger)
}
