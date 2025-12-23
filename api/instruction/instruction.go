// Package instruction 定义了指令执行相关的API接口
// 提供指令执行等功能，用于HTTP API层
package instruction

import (
	"context"
	"node/api/instruction/v1"
)

// IInstructionV1 是指令管理接口，定义了指令执行相关的所有API方法
// 该接口由控制器层实现，用于处理指令执行的HTTP请求
type IInstructionV1 interface {
	// Instruction 在指定节点的指定标签页上执行指令列表
	// 接收指令列表，通过WebSocket发送给节点执行，并等待执行结果返回
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: 执行指令的请求参数，包含节点ID、标签页ID和指令列表
	// 返回值: res是指令执行结果响应，包含所有指令的执行结果；err是错误信息（如果有）
	Instruction(ctx context.Context, req *v1.InstructionReq) (res *v1.InstructionRes, err error)

	// GetResult 获取指令执行结果
	// 根据指令ID查询指令的执行结果
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: 获取结果的请求参数，包含指令ID
	// 返回值: res是指令执行结果响应；err是错误信息（如果结果不存在或其他错误）
	GetResult(ctx context.Context, req *v1.GetResultReq) (res *v1.GetResultRes, err error)

	// GetResults 批量获取指令执行结果
	// 根据指令ID列表批量查询指令的执行结果
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: 批量获取结果的请求参数，包含指令ID列表
	// 返回值: res是批量获取结果响应，包含成功获取的结果、仍在执行中的指令ID和获取失败的指令ID；err是错误信息（如果有）
	GetResults(ctx context.Context, req *v1.GetResultsReq) (res *v1.GetResultsRes, err error)
}

