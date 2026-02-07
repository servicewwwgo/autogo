// Package v1 定义了指令执行API的v1版本请求和响应结构
//
// 业务逻辑：提供指令执行的HTTP API接口定义，接收客户端请求并在远程节点的指定标签页上执行指令列表，
// 实现浏览器自动化控制功能，支持页面操作、元素查找、脚本执行等指令功能，满足自动化测试和爬虫需求。
//
// 实现方式：使用GoFrame框架的API定义结构，通过g.Meta标签定义路由元数据，包括API路径、HTTP方法、标签和摘要信息，
// 支持路径参数、查询参数和请求体参数，通过WebSocket与节点通信实现异步指令执行和结果收集。
//
// 注意事项：
//   - 指令执行是异步的，API立即返回，结果通过轮询方式获取
//   - 支持多种指令类型：navigate, executeScript, findElement, input, keyboard, mouse等
//   - 指令执行结果存储在结果管理器中，通过GetResult API查询
//   - 节点不在线时指令下发会失败，需要确保节点已连接
//
// 相关代码：
//   - internal/controller/instruction/instruction.go - 指令控制器实现
//   - internal/logic/instruction/instruction.go - 指令执行逻辑层
//   - internal/websocket/server.go - WebSocket服务器处理指令
//   - internal/manager/instruction_result_manager.go - 指令结果管理器
package v1

import (
	"autogo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// InstructionReq 是执行指令的请求结构
//
// 业务逻辑：定义执行指令的请求参数，接收节点ID和指令列表，用于在指定节点的指定标签页上执行浏览器自动化指令，
// 实现页面导航、元素操作、脚本执行等功能，满足自动化测试和爬虫场景的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/instruction/{node_id}，方法为POST，标签为Instruction，
// 节点ID从URL路径中获取，指令列表从请求体中获取，使用entity.Instruction结构体定义指令格式。
//
// 注意事项：
//   - node_id是必填项，必须存在于URL路径中，节点必须在线
//   - instructions是必填项，必须包含至少一个指令
//   - 支持的指令类型：navigate, executeScript, findElement, input, keyboard, mouse, getAttribute, setAttribute, screenshot等
//   - 指令执行是异步的，API立即返回，结果通过GetResult API查询
//   - 如果30秒内未收到所有指令的结果，未完成的指令ID会在响应中返回
//
// 相关代码：
//   - internal/controller/instruction/instruction.go - Instruction方法处理此请求
//   - internal/logic/instruction/instruction.go - ExecuteInstructions函数执行指令
//   - internal/model/entity/instruction.go - Instruction结构体定义
type InstructionReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/instruction/{node_id}/{tabId}，其中{node_id}和{tabId}是路径参数
	// method: HTTP方法为POST
	// tags: API标签为Instruction，用于API文档分组
	// summary: API摘要为"运行指令"
	g.Meta `path:"/api/instruction/{node_id}" tags:"Instruction" method:"post" summary:"运行指令"`
	// NodeID 是节点ID，从URL路径中获取，必填项
	// in:"path" 表示该参数来自URL路径
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"path" v:"required" dc:"节点ID"`
	// Instructions 是要执行的指令列表，从请求体中获取，必填项
	// 使用 json.RawMessage 延迟解析，支持多种指令类型
	// 每个指令必须包含 type 字段来标识指令类型
	// 支持的指令类型：navigate, executeScript, findElement, input, keyboard, mouse, getAttribute, setAttribute, screenshot
	// v:"required" 表示该参数为必填项
	// dc:"指令列表" 是参数描述，用于API文档
	Instructions []entity.Instruction `json:"instructions" v:"required" dc:"指令列表"`
}

// InstructionRes 是执行指令的响应结构
//
// 业务逻辑：返回指令下发的结果，包括下发是否成功、已收到的执行结果和未完成的指令ID列表，
// 用于告知客户端指令执行状态，支持异步结果查询机制，满足长时间执行指令的场景需求。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，包含成功标志、消息、结果列表和待处理指令ID列表，
// 结果列表包含在等待期间收到的所有指令执行结果，待处理指令ID列表包含30秒内未收到结果的指令ID。
//
// 注意事项：
//   - success为true表示指令已成功发送到节点，false表示发送失败（如节点不在线）
//   - results包含在等待30秒期间收到的所有指令执行结果，可能不完整
//   - pending_instruction_ids包含30秒内未收到结果的指令ID，需要通过GetResult API继续查询
//   - 如果所有指令都在30秒内完成，pending_instruction_ids为空
//
// 相关代码：
//   - internal/controller/instruction/instruction.go - Instruction方法返回此响应
//   - internal/logic/instruction/instruction.go - ExecuteInstructions函数构建此响应
//   - internal/model/entity/instruction.go - InstructionResult结构体定义
type InstructionRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// Success 表示指令是否成功下发
	// true 表示指令已成功发送到节点，false 表示发送失败
	Success bool `json:"success" dc:"指令下发是否成功"`
	// Message 是响应消息，用于描述指令下发的结果
	Message string `json:"message,omitempty" dc:"响应消息"`
	// Results 是已收到的指令执行结果列表
	// 在等待30秒期间收到的结果会包含在此列表中
	Results []entity.InstructionResult `json:"results,omitempty" dc:"已收到的指令执行结果列表"`
	// PendingInstructionIDs 是未完成的指令ID列表
	// 如果30秒内未收到某些指令的结果，这些指令的ID会列在此处
	// 用户可以通过GetResult API继续等待获取这些指令的结果
	PendingInstructionIDs []string `json:"pending_instruction_ids,omitempty" dc:"未完成的指令ID列表"`
}

// GetResultReq 是获取指令执行结果的请求结构
//
// 业务逻辑：定义获取指令执行结果的请求参数，根据指令ID查询指令的执行结果，
// 用于异步获取指令执行结果，支持长时间执行的指令结果查询，满足异步执行场景的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/instruction/result/{instruction_id}，方法为GET，标签为Instruction，
// 指令ID从URL路径中获取，通过指令结果管理器查询结果，如果结果不存在则返回错误。
//
// 注意事项：
//   - instruction_id是必填项，必须存在于URL路径中
//   - 如果指令结果不存在，API会返回错误，表示结果尚未返回或已过期
//   - 结果管理器可能有容量限制，超出限制时旧结果可能被丢弃
//   - 建议在指令下发后定期轮询此API获取结果
//
// 相关代码：
//   - internal/controller/instruction/instruction.go - GetResult方法处理此请求
//   - internal/logic/instruction/instruction.go - GetInstructionResult函数查询结果
//   - internal/manager/instruction_result_manager.go - GetResult方法获取结果
type GetResultReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/instruction/result/{instruction_id}，其中{instruction_id}是路径参数
	// method: HTTP方法为GET
	// tags: API标签为Instruction，用于API文档分组
	// summary: API摘要为"获取指令执行结果"
	g.Meta `path:"/api/instruction/result/{instruction_id}" tags:"Instruction" method:"get" summary:"获取指令执行结果"`
	// InstructionID 是指令ID，从URL路径中获取，必填项
	// in:"path" 表示该参数来自URL路径
	// v:"required" 表示该参数为必填项
	// dc:"指令ID" 是参数描述，用于API文档
	InstructionID string `json:"instruction_id" in:"path" v:"required" dc:"指令ID"`
}

// GetResultRes 是获取指令执行结果的响应结构
//
// 业务逻辑：返回指令执行结果，包含执行是否成功、错误信息、执行时长和返回的数据，
// 用于告知客户端指令执行的最终结果，支持成功和失败两种状态，满足结果查询和错误处理的需求。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，使用内联方式嵌入entity.InstructionResult结构体，
// 直接返回指令执行结果的所有字段，包括成功标志、错误信息、执行时长和返回数据。
//
// 注意事项：
//   - 使用内联方式嵌入InstructionResult，所有字段直接暴露在响应中
//   - success为true表示指令执行成功，false表示执行失败
//   - error字段包含错误信息（如果有），duration包含执行时长（毫秒）
//   - data字段包含指令执行的返回数据，类型取决于指令类型
//
// 相关代码：
//   - internal/controller/instruction/instruction.go - GetResult方法返回此响应
//   - internal/logic/instruction/instruction.go - GetInstructionResult函数构建此响应
//   - internal/model/entity/instruction.go - InstructionResult结构体定义
type GetResultRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// InstructionResult 是指令执行结果
	entity.InstructionResult `json:",inline"`
}
