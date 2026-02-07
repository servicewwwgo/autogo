package instruction

import (
	v1 "autogo/api/instruction/v1"
	logic "autogo/internal/logic/instruction"
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

// Instruction 处理执行指令的HTTP请求
//
// 业务逻辑：接收客户端发起的指令执行请求，在指定的远程节点的指定标签页上执行指令列表，
// 实现浏览器自动化控制功能，支持页面操作、元素查找、脚本执行等指令功能，满足自动化测试和爬虫需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的Instruction方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点必须在线才能执行指令，否则逻辑层会返回错误
//   - 指令执行是异步的，通过WebSocket与节点通信
//   - 执行结果通过结果管理器异步返回，默认超时时间为5分钟
//   - 请求参数中的NodeID、TabID、Instructions字段必须有效
//   - 指令列表中的每个指令都会按顺序执行
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 执行指令的请求参数，包含节点ID、标签页ID和指令列表
//
// 返回值：
//   - res: 指令执行结果响应，包含所有指令的执行结果和状态信息
//   - err: 错误信息，如果节点不存在、节点离线或执行失败时返回
//
// 相关代码：
//   - internal/logic/instruction/instruction.go - Instruction() 方法实现业务逻辑
//   - internal/websocket/server.go - WebSocket服务器处理指令
//   - internal/manager/instruction_result_manager.go - 指令结果管理器
func (c *ControllerV1) Instruction(ctx context.Context, req *v1.InstructionReq) (res *v1.InstructionRes, err error) {
	g.Log().Infof(ctx, "收到执行指令请求: node_id=%s, instruction_count=%d", req.NodeID, len(req.Instructions))
	return logic.New().Instruction(ctx, req)
}

// GetResult 处理获取指令执行结果的HTTP请求
//
// 业务逻辑：接收客户端发起的获取指令执行结果请求，根据指令ID查询执行结果，
// 实现结果查询功能，允许客户端异步获取之前提交的指令执行结果，支持结果轮询机制。
//
// 实现方式：记录请求日志后，直接调用逻辑层的GetResult方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 指令ID必须有效，否则逻辑层会返回错误
//   - 结果是一次性消费的，获取后会被删除
//   - 如果结果不存在或已过期，逻辑层会返回相应的错误
//   - 结果查询是同步的，直接从结果管理器中获取
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 获取结果的请求参数，包含指令ID
//
// 返回值：
//   - res: 指令执行结果响应，包含指令的执行结果和状态信息
//   - err: 错误信息，如果结果不存在、已过期或其他错误时返回
//
// 相关代码：
//   - internal/logic/instruction/instruction.go - GetResult() 方法实现业务逻辑
//   - internal/manager/instruction_result_manager.go - 指令结果管理器
func (c *ControllerV1) GetResult(ctx context.Context, req *v1.GetResultReq) (res *v1.GetResultRes, err error) {
	g.Log().Infof(ctx, "收到获取指令执行结果请求: instruction_id=%s", req.InstructionID)
	return logic.New().GetResult(ctx, req)
}
