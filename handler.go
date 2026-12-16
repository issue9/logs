// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

// Handler 日志后端的处理接口
type Handler interface {
	// Handle 将 r 写入日志
	//
	// r 中各个字段的名称由处理器自行决定。
	// rawAttrs 是传递给 [Handler.Prepare] 的 attrs 参数。
	// attrs 是由 [Handler.Prepare] 预处理之后返回的数据。
	// 这两者是同一份数据的不同形式。
	//
	// 此方法的返回错误会由 [WithErrorHandler] 指定的方法统一处理。
	//
	// NOTE: 此方法应该保证输出内容与其它内容不在同一行上。
	// 比如添加换行符等，当然对接的日志系统本身会添加换行则不需要额外添加。
	Handle(r *Record, attrs []byte, rawAttrs []Attr) error

	// Prepare 对 attrs 进行预处理存入 dest 并返回
	//
	// 如果返回了错误信息，那么应该同时原样返回 dest 而不是 nil。
	Prepare(dest []byte, attrs []Attr) ([]byte, error)
}

// FreeableHandler 一个带释放功能的 [Handler]
type FreeableHandler interface {
	Handler

	// Free 释放当前对象
	Free()
}
