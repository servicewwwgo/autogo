// Package instruction 实现了指令执行相关的业务逻辑
// 逻辑层负责处理具体的业务逻辑，包括验证节点和标签页、通过WebSocket发送指令等
package instruction

import (
	"context"
	"fmt"
	"time"

	v1 "node/api/instruction/v1"
	"node/internal/consts"
	"node/internal/model/entity"
	"node/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sInstruction 是指令逻辑实现结构体
// 包含指令执行相关的所有业务逻辑方法
type sInstruction struct{}

// New 创建并返回一个新的指令逻辑实例
// 返回指令逻辑实现对象，用于处理指令执行相关的业务逻辑
func New() *sInstruction {
	return &sInstruction{}
}

// Instruction 在指定节点的指定标签页上执行指令列表
// 验证节点和标签页是否存在，通过WebSocket发送指令到节点，返回下发成功与否
// ctx: 请求上下文，用于日志记录和请求取消
// req: 执行指令的请求参数，包含节点ID、标签页ID和指令列表
// 返回值: res是指令下发响应，包含下发是否成功；err是错误信息（如果有）
func (s *sInstruction) Instruction(ctx context.Context, req *v1.InstructionReq) (res *v1.InstructionRes, err error) {
	g.Log().Infof(ctx, "开始执行指令: node_id=%s, tab_id=%d, instruction_count=%d", req.NodeID, req.TabID, len(req.Instructions))

	// 从服务层获取节点管理器实例
	nodeManager := service.GetNodeManager()

	// 检查节点是否在线，如果不在线则返回错误
	if !nodeManager.IsNodeOnline(req.NodeID) {
		g.Log().Errorf(ctx, "节点不在线: node_id=%s", req.NodeID)
		return nil, fmt.Errorf("节点不在线: node_id=%s", req.NodeID)
	}

	g.Log().Infof(ctx, "节点在线检查通过: node_id=%s", req.NodeID)

	// 从服务层获取标签页管理器实例
	tabManager := service.GetTabManager()

	// 检查标签页是否存在，如果不存在则返回错误
	_, exists := tabManager.GetTab(req.NodeID, req.TabID)

	if !exists {
		g.Log().Errorf(ctx, "标签页不存在: node_id=%s, tab_id=%d", req.NodeID, req.TabID)
		return nil, fmt.Errorf("标签页不存在: node_id=%s, tab_id=%d", req.NodeID, req.TabID)
	}

	g.Log().Infof(ctx, "标签页存在检查通过: node_id=%s, tab_id=%d", req.NodeID, req.TabID)

	// 解析指令列表为具体类型（用于验证和日志）
	parsedInstructions, err := req.ParseInstructions()

	if err != nil {
		g.Log().Errorf(ctx, "解析指令失败: node_id=%s, tab_id=%d, error=%v", req.NodeID, req.TabID, err)
		return nil, fmt.Errorf("解析指令失败: %v", err)
	}

	g.Log().Infof(ctx, "指令解析成功: node_id=%s, tab_id=%d, instruction_count=%d", req.NodeID, req.TabID, len(parsedInstructions))

	// 记录每个指令的类型信息
	for i, inst := range parsedInstructions {
		g.Log().Infof(ctx, "指令[%d]: type=%s, instructionID=%s", i, inst.Type, inst.InstructionID)
	}

	// 从服务层获取WebSocket服务器实例
	wsServer := service.GetWebSocketServer()

	// 构建WebSocket指令消息，包含消息类型和指令列表
	// 使用原始 JSON 数据发送，保持指令的完整结构（包括具体类型的字段）
	// 将 json.RawMessage 数组转换为 any 类型，保持原始 JSON 格式
	instructionsMsg := entity.WSInstructionsMessage{
		Type: consts.MsgTypeInstructions, // 消息类型为指令消息
		Data: req.Instructions,           // 指令列表数据（json.RawMessage 数组，保持原始格式）
	}

	// 通过WebSocket发送指令消息到指定节点
	if err := wsServer.SendToNode(req.NodeID, instructionsMsg); err != nil {
		g.Log().Errorf(ctx, "发送指令失败: node_id=%s, error=%v", req.NodeID, err)
		return nil, err
	}

	// 记录日志，记录成功发送的指令信息
	g.Log().Infof(ctx, "指令已发送: node_id=%s, tab_id=%d, instruction_count=%d", req.NodeID, req.TabID, len(req.Instructions))

	return &v1.InstructionRes{Success: true, Message: "指令已成功下发"}, nil
}

// GetResult 根据指令ID获取指令执行结果
//
// 从指令结果管理器中查询指定指令ID的执行结果。
// 如果结果不存在，会等待结果返回（最多等待30秒）。
// WaitResult 方法内部会先检查结果是否存在，存在则直接返回，不存在则等待。
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 获取结果的请求参数，包含指令ID
//
// Returns:
//   - *v1.GetResultRes: 指令执行结果响应
//   - error: 错误信息（如果结果不存在或等待超时）
func (s *sInstruction) GetResult(ctx context.Context, req *v1.GetResultReq) (*v1.GetResultRes, error) {
	g.Log().Infof(ctx, "开始获取指令执行结果: instruction_id=%s", req.InstructionID)

	// 从服务层获取指令结果管理器实例
	instructionResultManager := service.GetInstructionResultManager()

	// 设置超时时间（默认30秒）
	defaultTimeout := 30 * time.Second

	// 等待指令执行结果（WaitResult 内部会先检查结果是否存在，存在则直接返回，不存在则等待）
	result, err := instructionResultManager.WaitResult(req.InstructionID, defaultTimeout)

	if err != nil {
		g.Log().Warningf(ctx, "获取指令执行结果失败: instruction_id=%s, error=%v", req.InstructionID, err)
		return nil, err
	}

	g.Log().Infof(ctx, "获取指令执行结果成功: instruction_id=%s, success=%v", req.InstructionID, result.Success)

	return &v1.GetResultRes{
		InstructionResult: *result,
	}, nil
}
