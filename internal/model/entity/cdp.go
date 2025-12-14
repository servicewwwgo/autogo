// Package entity 定义了Chrome DevTools Protocol (CDP) 相关的数据实体结构
// 包括CDP命令的结构和CDP命令执行结果的结构
package entity

// CDPCommand 表示一个Chrome DevTools Protocol命令实体
// CDP命令用于直接与Chrome浏览器进行底层交互，执行各种浏览器操作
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
// 包含命令类型、命令ID、执行是否成功以及返回的数据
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
