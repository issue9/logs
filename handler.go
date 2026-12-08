// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package logs

// Handler 日志后端的处理接口
//
// 根 [Handler] 仅起到工厂的作用，并不参与实际的内容输出，
// 只有由 [Handler.New] 构建的对象才会真正地参与内容输出。
// 所以像 [handlers.Dispatch] 这种本身的 Handle 不作为，
// 而由 [Handler.New] 返回的 [Handler.Handle] 有处理能力是可行的。
// 用户也不应该直接调用根 Handler 的 Handle 输出内容，可能会失败。
type Handler interface {
	// Handle 将 [Record] 写入日志
	//
	// [Record] 中各个字段的名称由处理器自行决定；
	// 此方法的返回错误会由 [WithErrorHandler] 指定的方法统一处理。
	//
	// NOTE: 此方法应该保证输出内容与其它内容不在同一行上。
	Handle(r *Record) error

	// New 根据当前对象的参数派生新的 [Handler] 对象
	//
	// lv 表示输出的日志级别；
	// attrs 表示日志属性；
	// 这两人个参数主要供 [Handler] 缓存这些数据以提升性能；
	//
	// 对于 attrs 中的重名问题并无规定，只要 [Handler] 自身能处理相应的情况即可。
	//
	// NOTE: 即使所有参数与当前实例相同，也应该返回一个新的对象。
	//
	// NOTE: attrs 中的键值已经被转换过，不可能为 [AttrMarshaler] 或 [localeutil.Stringer] 类型。
	New(lv Level, attrs []Attr) Handler

	// Free 释放当前对象
	//
	// 实现者如果未作池化处理，可以是个空函数。但是操作必须是幂等的。
	Free()
}
