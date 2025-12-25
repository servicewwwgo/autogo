// Package entity 定义了HTTP请求相关的数据实体结构
// 包括HTTP请求的结构和HTTP请求执行结果的结构
package entity

// HTTPCommand 表示一个HTTP请求命令实体
// HTTP命令用于在浏览器节点上执行HTTP请求，获取远程资源
type HTTPCommand struct {
	// Type 是命令的类型，用于标识要执行的命令类型（如http、https等）
	// 该字段为必填项，使用v:"required"进行验证
	Type string `json:"type" v:"required" dc:"命令类型"`
	// ID 是命令的唯一标识符，用于跟踪和匹配命令的执行结果
	// 该字段为必填项，使用v:"required"进行验证
	ID string `json:"id" v:"required" dc:"命令ID"`
	// Data 是命令的具体数据，类型为any，包含HTTP命令所需的参数
	Data any `json:"data" dc:"命令数据"`
}

// HTTPResult 表示HTTP请求执行的结果
// 包含请求ID、执行是否成功以及返回的数据
type HTTPResult struct {
	// Type 是命令的类型，与HTTPCommand中的Type对应
	Type string `json:"type"`
	// ID 是请求的ID，与HTTPCommand中的ID对应，用于匹配命令和结果
	ID string `json:"id"`
	// Success 表示请求是否执行成功，true表示成功，false表示失败
	Success bool `json:"success"`
	// Data 是请求执行后返回的数据，类型为any，包含HTTP请求的返回值或错误信息
	Data any `json:"data"`
}
