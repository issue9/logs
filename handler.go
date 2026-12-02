// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

// Handler 日志后端的处理接口
//
// 传递给 [New] 的 [Handler] 并不参与实际的内容输出，
// 只有由 [Handler.New] 构建的对象才会真正地参与内容输出。
// 所以像 [handlers.Dispatch] 这种本身的 Handle 不作为，
// 而由 [Handler.New] 返回的 [Handler.Handle] 有处理能力是可行的。
type Handler interface {
	// Handle 将 [Record] 写入日志
	//
	// [Record] 中各个字段的名称由处理器自行决定；
	// detail 表示是否显示错误的堆栈信息；
	// 此方法的返回错误会由 [WithErrorHandler] 指定的方法统一处理。
	//
	// NOTE: 此方法应该保证输出内容是以换行符作为结尾。
	Handle(r *Record) error

	// New 根据当前对象的参数派生新的 [Handler] 对象
	//
	// detail 表示是否需要显示错误的调用堆栈信息；
	// lv 表示输出的日志级别；
	// attrs 表示日志属性；
	// 这三个参数主要供 [Handler] 缓存这些数据以提升性能；
	//
	// 对于重名的问题并无规定，只要 [Handler] 自身能处理相应的情况即可。
	//
	// NOTE: 即便所有的参数均为零值，也应该返回一个新的对象。
	New(detail bool, lv Level, attrs []Attr) Handler

	// Free 释放当前对象
	//
	// 实现者如果未作池化处理，可以是个空函数。但是操作必须是幂等的。
	Free()
}
