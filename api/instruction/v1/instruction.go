// Package v1 定义了指令执行API的v1版本请求和响应结构
// 包含指令执行的请求参数和响应数据结构
package v1

import (
	"encoding/json"
	"fmt"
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
	Instructions []json.RawMessage `json:"instructions" v:"required" dc:"指令列表"`
}

// ParseInstructions 解析指令列表为具体的指令类型
// 根据每个指令的 type 字段，将其解析为对应的具体指令类型
// 返回解析后的指令列表（基础 Instruction 结构）和错误信息
func (req *InstructionReq) ParseInstructions() ([]entity.Instruction, error) {
	instructions := make([]entity.Instruction, 0, len(req.Instructions))

	for i, rawInst := range req.Instructions {
		// 使用实体层的解析函数解析基础指令
		baseInst, err := entity.ParseInstruction(rawInst)
		if err != nil {
			return nil, fmt.Errorf("解析指令[%d]失败: %v", i, err)
		}
		instructions = append(instructions, *baseInst)
	}

	return instructions, nil
}

// ParseInstructionsToSpecific 解析指令列表为具体的指令类型
// 根据每个指令的 type 字段，将其解析为对应的具体指令类型
// 返回解析后的具体指令类型列表（any 类型）和错误信息
func (req *InstructionReq) ParseInstructionsToSpecific() ([]any, error) {
	instructions := make([]any, 0, len(req.Instructions))

	for i, rawInst := range req.Instructions {
		// 使用实体层的解析函数解析为具体类型
		specificInst, err := entity.ParseInstructionToSpecific(rawInst)
		if err != nil {
			return nil, fmt.Errorf("解析指令[%d]失败: %v", i, err)
		}
		instructions = append(instructions, specificInst)
	}

	return instructions, nil
}

// InstructionRes 是执行指令的响应结构
// 只返回指令下发成功与否，不返回执行结果
type InstructionRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// Success 表示指令是否成功下发
	// true 表示指令已成功发送到节点，false 表示发送失败
	Success bool `json:"success" dc:"指令下发是否成功"`
	// Message 是响应消息，用于描述指令下发的结果
	Message string `json:"message,omitempty" dc:"响应消息"`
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
