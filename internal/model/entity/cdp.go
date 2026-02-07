// Package entity 定义了Chrome DevTools Protocol (CDP) 相关的数据实体结构
// 包括CDP命令的结构和CDP命令执行结果的结构
package entity

// CDPCommand 表示一个Chrome DevTools Protocol命令实体
//
// 业务逻辑：封装CDP命令请求，用于通过WebSocket向浏览器节点发送底层CDP命令，
// 实现对Chrome浏览器的直接控制，支持页面导航、脚本执行、DOM操作等高级浏览器功能。
//
// 实现方式：使用结构体定义命令类型、唯一ID和命令数据，通过JSON序列化传输，
// Type和ID字段使用v:"required"标签进行必填验证，Data字段使用any类型支持任意CDP命令参数。
//
// 注意事项：
//   - Type和ID为必填字段，缺少任一字段会导致验证失败
//   - ID必须全局唯一，用于匹配命令和结果，建议使用UUID或时间戳+随机数
//   - Data字段类型为any，需要根据不同的CDP命令类型传入对应的参数结构
//   - 命令通过WebSocket异步发送，需要通过ID匹配对应的执行结果
//
// 相关代码：
//   - internal/logic/cdp/cdp.go - CDP() 函数构建并发送CDP命令
//   - internal/websocket/server.go - handleCDPMessage() 函数处理CDP命令执行结果
//   - internal/manager/cdp_result_manager.go - 管理CDP命令执行结果的存储和查询
type CDPCommand struct {
	// Type 是CDP命令的类型，用于标识要执行的CDP命令类型（如Page.navigate、Runtime.evaluate等）
	// 该字段为必填项，使用v:"required"进行验证
	Type string `json:"type" v:"required" dc:"命令类型"`
	// ID 是命令的唯一标识符，用于跟踪和匹配命令的执行结果
	// 该字段为必填项，使用v:"required"进行验证
	ID string `json:"id" v:"required" dc:"命令ID"`
	// Data 是命令的具体数据，类型为any，包含CDP命令所需的参数
	Data any `json:"data" dc:"命令数据"`
}

// CDPResult 表示CDP命令执行的结果
//
// 业务逻辑：封装CDP命令的执行结果，用于从浏览器节点返回命令执行状态和返回数据，
// 支持异步命令执行模式，通过ID匹配对应的命令请求，实现请求-响应模式的CDP命令交互。
//
// 实现方式：使用结构体定义结果类型、命令ID、成功标志和返回数据，通过JSON序列化传输，
// Success字段标识执行是否成功，Data字段使用any类型支持任意CDP命令返回值。
//
// 注意事项：
//   - ID必须与对应的CDPCommand.ID匹配，用于关联命令和结果
//   - Success为false时，Data字段通常包含错误信息
//   - 结果通过CDPResultManager管理，支持超时等待机制（默认5分钟）
//   - 结果是一次性消费的，获取后会被删除，多个等待者只有第一个能获取到结果
//
// 相关代码：
//   - internal/manager/cdp_result_manager.go - AddResult() 和 WaitResult() 函数管理结果
//   - internal/logic/cdp/cdp.go - CDP() 函数等待并返回CDP命令执行结果
//   - internal/websocket/server.go - handleCDPMessage() 函数接收并存储CDP命令执行结果
type CDPResult struct {
	// Type 是CDP命令的类型，与CDPCommand中的Type对应
	Type string `json:"type"`
	// ID 是命令的ID，与CDPCommand中的ID对应，用于匹配命令和结果
	ID string `json:"id"`
	// Success 表示命令是否执行成功，true表示成功，false表示失败
	Success bool `json:"success"`
	// Data 是命令执行后返回的数据，类型为any，包含CDP命令的返回值或错误信息
	Data any `json:"data"`
}
