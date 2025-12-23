// Package v1 定义了指令执行API的v1版本请求和响应结构
// 包含指令执行的请求参数和响应数据结构
package v1

import (
	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// InstructionReq 是执行指令的请求结构
// 需要提供节点ID、标签页ID和要执行的指令列表
// 支持多种指令类型：navigate, executeScript, findElement, input, keyboard, mouse, getAttribute, setAttribute, screenshot等
type InstructionReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/instruction/{node_id}/{tabId}，其中{node_id}和{tabId}是路径参数
	// method: HTTP方法为POST
	// tags: API标签为Instruction，用于API文档分组
	// summary: API摘要为"运行指令"
	g.Meta `path:"/api/instruction/{node_id}/{tabId}" tags:"Instruction" method:"post" summary:"运行指令"`
	// NodeID 是节点ID，从URL路径中获取，必填项
	// in:"path" 表示该参数来自URL路径
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"path" v:"required" dc:"节点ID"`
	// TabID 是标签页ID，从URL路径中获取，必填项
	// in:"path" 表示该参数来自URL路径
	// v:"required" 表示该参数为必填项
	// dc:"标签页ID" 是参数描述，用于API文档
	TabID int `json:"tabId" in:"path" v:"required" dc:"标签页ID"`
	// Instructions 是要执行的指令列表，从请求体中获取，必填项
	// 使用 json.RawMessage 延迟解析，支持多种指令类型
	// 每个指令必须包含 type 字段来标识指令类型
	// 支持的指令类型：navigate, executeScript, findElement, input, keyboard, mouse, getAttribute, setAttribute, screenshot
	// v:"required" 表示该参数为必填项
	// dc:"指令列表" 是参数描述，用于API文档
	Instructions []entity.Instruction `json:"instructions" v:"required" dc:"指令列表"`
}

// InstructionRes 是执行指令的响应结构
// 返回指令下发成功与否，以及已收到的执行结果和未完成的指令ID列表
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
// 需要提供指令ID来查询执行结果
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
// 返回指令执行结果，包含执行是否成功、错误信息、执行时长和返回的数据
type GetResultRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// InstructionResult 是指令执行结果
	entity.InstructionResult `json:",inline"`
}

// GetResultsReq 是批量获取指令执行结果的请求结构
// 需要提供指令ID列表来批量查询执行结果
type GetResultsReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/instruction/results
	// method: HTTP方法为POST
	// tags: API标签为Instruction，用于API文档分组
	// summary: API摘要为"批量获取指令执行结果"
	g.Meta `path:"/api/instruction/results" tags:"Instruction" method:"post" summary:"批量获取指令执行结果"`
	// InstructionIDs 是指令ID列表，从请求体中获取，必填项
	// v:"required" 表示该参数为必填项
	// dc:"指令ID列表" 是参数描述，用于API文档
	InstructionIDs []string `json:"instruction_ids" v:"required" dc:"指令ID列表"`
}

// GetResultsRes 是批量获取指令执行结果的响应结构
// 返回批量获取的结果，包含成功获取的结果、仍在执行中的指令ID和获取失败的指令ID
type GetResultsRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// Results 是成功获取的指令结果列表
	// 包含已完成的指令执行结果
	Results []entity.InstructionResult `json:"results" dc:"成功获取的指令结果列表"`
	// PendingInstructionIDs 是仍在执行中的指令ID列表
	// 这些指令在等待超时时间内仍未完成
	PendingInstructionIDs []string `json:"pending_instruction_ids" dc:"仍在执行中的指令ID列表"`
	// FailedInstructionIDs 是获取失败的指令ID列表
	// 这些指令可能不存在或已过期
	FailedInstructionIDs []string `json:"failed_instruction_ids" dc:"获取失败的指令ID列表"`
}