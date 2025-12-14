// Package v1 定义了指令执行API的v1版本请求和响应结构
// 包含指令执行的请求参数和响应数据结构
package v1

import (
	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// InstructionReq 是执行指令的请求结构
// 需要提供节点ID、标签页ID和要执行的指令列表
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
	// 包含多个指令对象，每个指令包含指令类型、数据、延迟、重试、超时等参数
	// v:"required" 表示该参数为必填项
	// dc:"指令列表" 是参数描述，用于API文档
	Instructions []entity.Instruction `json:"instructions" v:"required" dc:"指令列表"`
}

// InstructionRes 是执行指令的响应结构
// 使用内联方式嵌入InstructionResults结构，直接返回指令执行结果
type InstructionRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// InstructionResults 是指令执行结果，使用内联方式嵌入
	// 包含标签页ID和所有指令的执行结果列表（成功/失败、错误信息、执行时长、返回数据等）
	entity.InstructionResults `json:",inline"`
}
