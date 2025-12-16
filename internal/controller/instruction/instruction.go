// Package instruction 实现了指令执行相关的控制器
// 控制器层负责接收HTTP请求，调用逻辑层处理业务，并返回响应
package instruction

import (
	"context"

	"node/api/instruction"
	v1 "node/api/instruction/v1"
	logic "node/internal/logic/instruction"

	"github.com/gogf/gf/v2/frame/g"
)

// ControllerV1 是指令控制器V1版本，实现了指令执行相关的API接口
// 该控制器负责处理指令执行的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的指令控制器V1实例
// 返回实现了IInstructionV1接口的控制器实例，用于处理指令执行的HTTP请求
func NewV1() instruction.IInstructionV1 {
	return &ControllerV1{}
}

// Instruction 处理执行指令的HTTP请求
// 接收HTTP请求，调用逻辑层在指定节点的指定标签页上执行指令列表，并返回执行结果
// ctx: 请求上下文，包含请求信息和取消信号
// req: 执行指令的请求参数，包含节点ID、标签页ID和指令列表
// 返回值: res是指令执行结果响应，包含所有指令的执行结果；err是错误信息（如果有）
func (c *ControllerV1) Instruction(ctx context.Context, req *v1.InstructionReq) (res *v1.InstructionRes, err error) {
	g.Log().Infof(ctx, "收到执行指令请求: node_id=%s, tab_id=%d, instruction_count=%d", req.NodeID, req.TabID, len(req.Instructions))
	res, err = logic.New().Instruction(ctx, req)
	if err != nil {
		g.Log().Errorf(ctx, "执行指令失败: node_id=%s, tab_id=%d, error=%v", req.NodeID, req.TabID, err)
	} else {
		g.Log().Infof(ctx, "指令下发成功: node_id=%s, tab_id=%d, success=%v", req.NodeID, req.TabID, res.Success)
	}
	return res, err
}

// GetResult 处理获取指令执行结果的HTTP请求
// 接收HTTP请求，调用逻辑层根据指令ID查询执行结果
// ctx: 请求上下文，包含请求信息和取消信号
// req: 获取结果的请求参数，包含指令ID
// 返回值: res是指令执行结果响应；err是错误信息（如果结果不存在或其他错误）
func (c *ControllerV1) GetResult(ctx context.Context, req *v1.GetResultReq) (res *v1.GetResultRes, err error) {
	g.Log().Infof(ctx, "收到获取指令执行结果请求: instruction_id=%s", req.InstructionID)
	res, err = logic.New().GetResult(ctx, req)
	if err != nil {
		g.Log().Errorf(ctx, "获取指令执行结果失败: instruction_id=%s, error=%v", req.InstructionID, err)
	} else {
		g.Log().Infof(ctx, "获取指令执行结果成功: instruction_id=%s, success=%v", req.InstructionID, res.Success)
	}
	return res, err
}
