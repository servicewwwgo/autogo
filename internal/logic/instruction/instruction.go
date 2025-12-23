// Package instruction 实现了指令执行相关的业务逻辑
// 逻辑层负责处理具体的业务逻辑，包括验证节点和标签页、通过WebSocket发送指令等
package instruction

import (
	"context"
	"fmt"
	"strings"
	"sync"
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

	// 如果标签页ID不为0，则检查标签页是否存在
	if req.TabID != 0 {
		// 从服务层获取标签页管理器实例
		tabManager := service.GetTabManager()

		// 检查标签页是否存在，如果不存在则返回错误
		_, exists := tabManager.GetTab(req.NodeID, req.TabID)

		if !exists {
			g.Log().Errorf(ctx, "标签页不存在: node_id=%s, tab_id=%d", req.NodeID, req.TabID)
			return nil, fmt.Errorf("标签页不存在: node_id=%s, tab_id=%d", req.NodeID, req.TabID)
		}
	}

	g.Log().Infof(ctx, "标签页存在检查通过: node_id=%s, tab_id=%d", req.NodeID, req.TabID)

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

	// 从服务层获取指令结果管理器实例
	instructionResultManager := service.GetInstructionResultManager()

	// 设置超时时间（默认180秒）
	timeout := 180 * time.Second
	g.Log().Infof(ctx, "开始等待指令执行结果: node_id=%s, tab_id=%d, instruction_count=%d, timeout=%v", req.NodeID, req.TabID, len(req.Instructions), timeout)

	// 收集所有指令的ID
	instructionIDs := make([]string, 0, len(req.Instructions))

	for _, instruction := range req.Instructions {
		if instruction.InstructionID != "" {
			instructionIDs = append(instructionIDs, instruction.InstructionID)
		}
	}

	// 如果没有指令ID，直接返回成功
	if len(instructionIDs) == 0 {
		g.Log().Warningf(ctx, "指令列表中没有有效的指令ID，跳过等待结果")
		return &v1.InstructionRes{
			Success: true,
			Message: "指令已成功下发（无指令ID，跳过等待结果）",
		}, nil
	}

	// 创建超时上下文
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 创建结果收集通道（带缓冲，容量等于指令数量）
	resultChan := make(chan struct {
		instructionID string
		result        *entity.InstructionResult
		err           error
	}, len(instructionIDs))

	// 使用WaitGroup确保所有WaitResult调用完成
	var wg sync.WaitGroup
	wg.Add(len(instructionIDs))

	// 并发执行所有WaitResult调用，每个调用都在WaitGroup管理下
	for _, instructionID := range instructionIDs {
		go func(id string) {
			// WaitResult调用在WaitGroup管理下执行
			defer wg.Done()

			// 等待指令执行结果（WaitResult内部有自己的超时机制）
			result, err := instructionResultManager.WaitResult(id, timeout)

			// 尝试发送结果到通道（使用select避免通道关闭后panic）
			select {
			case resultChan <- struct {
				instructionID string
				result        *entity.InstructionResult
				err           error
			}{instructionID: id, result: result, err: err}:
				// 成功发送结果
			case <-timeoutCtx.Done():
				// 主循环已超时，使用非阻塞发送避免阻塞
				select {
				case resultChan <- struct {
					instructionID string
					result        *entity.InstructionResult
					err           error
				}{instructionID: id, result: result, err: err}:
					// 成功发送延迟的结果
				default:
					// 通道已满或已关闭，丢弃结果（用户可以通过GetResult API获取）
				}
			}
		}(instructionID)
	}

	// 启动goroutine：等待所有WaitResult完成，然后关闭通道
	go func() {
		wg.Wait()
		// 安全关闭通道（此时所有goroutine都已完成，不会再有发送操作）
		close(resultChan)
	}()

	// 收集结果
	results := make([]entity.InstructionResult, 0)
	completedIDs := make(map[string]bool)

	// 从通道接收结果，直到通道关闭或超时
	for {
		select {
		case res, ok := <-resultChan:
			if !ok {
				// 通道已关闭，所有WaitResult调用都已完成
				goto done
			}

			// 无论成功还是失败，都标记为已完成
			completedIDs[res.instructionID] = true

			if res.err == nil && res.result != nil {
				// 成功收到结果
				results = append(results, *res.result)
				g.Log().Infof(ctx, "收到指令执行结果: instruction_id=%s, success=%v", res.instructionID, res.result.Success)
			} else {
				// 等待失败（可能是超时）
				g.Log().Warningf(ctx, "等待指令执行结果失败: instruction_id=%s, error=%v", res.instructionID, res.err)
			}

			// 如果已收到所有结果，提前退出
			if len(completedIDs) >= len(instructionIDs) {
				goto done
			}

		case <-timeoutCtx.Done():
			// 超时，停止等待（WaitGroup中的goroutine会继续运行直到完成）
			g.Log().Warningf(ctx, "等待指令执行结果超时: node_id=%s, tab_id=%d, received=%d, total=%d", req.NodeID, req.TabID, len(completedIDs), len(instructionIDs))
			goto done
		}
	}

done:
	// 收集未完成的指令ID
	pendingIDs := make([]string, 0)
	for _, instructionID := range instructionIDs {
		if !completedIDs[instructionID] {
			pendingIDs = append(pendingIDs, instructionID)
		}
	}

	// 构建响应消息
	message := fmt.Sprintf("指令已成功下发，已收到 %d/%d 个结果", len(results), len(instructionIDs))

	if len(pendingIDs) > 0 {
		message += fmt.Sprintf("，%d 个指令结果未完成，可通过GetResult API继续获取", len(pendingIDs))
	}

	g.Log().Infof(ctx, "指令执行结果收集完成: node_id=%s, tab_id=%d, received=%d, pending=%d", req.NodeID, req.TabID, len(results), len(pendingIDs))

	return &v1.InstructionRes{
		Success:               true,
		Message:               message,
		Results:               results,
		PendingInstructionIDs: pendingIDs,
	}, nil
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

	// 设置超时时间（默认180秒）
	defaultTimeout := 180 * time.Second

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

// GetResults 批量获取指令执行结果
//
// 从指令结果管理器中批量查询指定指令ID列表的执行结果。
// 对于每个指令ID，如果结果不存在，会等待结果返回（最多等待30秒）。
// 返回成功获取的结果、仍在执行中的指令ID和获取失败的指令ID。
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 批量获取结果的请求参数，包含指令ID列表
//
// Returns:
//   - *v1.GetResultsRes: 批量获取结果响应，包含成功获取的结果、仍在执行中的指令ID和获取失败的指令ID
//   - error: 错误信息（如果有）
func (s *sInstruction) GetResults(ctx context.Context, req *v1.GetResultsReq) (*v1.GetResultsRes, error) {
	g.Log().Infof(ctx, "开始批量获取指令执行结果: instruction_count=%d", len(req.InstructionIDs))

	if len(req.InstructionIDs) == 0 {
		g.Log().Warningf(ctx, "指令ID列表为空")
		return &v1.GetResultsRes{
			Results:               []entity.InstructionResult{},
			PendingInstructionIDs: []string{},
			FailedInstructionIDs:  []string{},
		}, nil
	}

	// 从服务层获取指令结果管理器实例
	instructionResultManager := service.GetInstructionResultManager()

	// 设置超时时间（默认180秒，最长等待180秒）
	defaultTimeout := 180 * time.Second

	// 创建结果收集通道（带缓冲，容量等于指令数量）
	resultChan := make(chan struct {
		instructionID string
		result        *entity.InstructionResult
		err           error
	}, len(req.InstructionIDs))

	// 使用WaitGroup确保所有WaitResult调用完成
	var wg sync.WaitGroup
	wg.Add(len(req.InstructionIDs))

	// 并发执行所有WaitResult调用，每个调用都在WaitGroup管理下
	for _, instructionID := range req.InstructionIDs {
		go func(id string) {
			// WaitResult调用在WaitGroup管理下执行
			defer wg.Done()

			// 等待指令执行结果（WaitResult内部会先检查结果是否存在，存在则直接返回，不存在则等待）
			result, err := instructionResultManager.WaitResult(id, defaultTimeout)

			// 发送结果到通道
			resultChan <- struct {
				instructionID string
				result        *entity.InstructionResult
				err           error
			}{instructionID: id, result: result, err: err}
		}(instructionID)
	}

	// 启动goroutine：等待所有WaitResult完成，然后关闭通道
	go func() {
		wg.Wait()
		// 安全关闭通道（此时所有goroutine都已完成，不会再有发送操作）
		close(resultChan)
	}()

	// 收集结果
	results := make([]entity.InstructionResult, 0)
	pendingIDs := make([]string, 0)
	failedIDs := make([]string, 0)

	// 从通道接收结果，直到通道关闭
	for res := range resultChan {
		if res.err == nil && res.result != nil {
			// 成功收到结果
			results = append(results, *res.result)
			g.Log().Infof(ctx, "收到指令执行结果: instruction_id=%s, success=%v", res.instructionID, res.result.Success)
		} else {
			// 等待失败（可能是超时或结果不存在）
			// 检查是否是超时错误（通常超时意味着指令仍在执行中）
			if res.err != nil {
				// 判断错误类型：如果是超时，则加入pending列表；否则加入failed列表
				errStr := res.err.Error()
				// 检查错误信息中是否包含"超时"关键字
				if strings.Contains(errStr, "超时") || strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") {
					pendingIDs = append(pendingIDs, res.instructionID)
					g.Log().Warningf(ctx, "指令仍在执行中: instruction_id=%s", res.instructionID)
				} else {
					failedIDs = append(failedIDs, res.instructionID)
					g.Log().Warningf(ctx, "获取指令执行结果失败: instruction_id=%s, error=%v", res.instructionID, res.err)
				}
			} else {
				// 没有错误但也没有结果，可能是结果不存在
				failedIDs = append(failedIDs, res.instructionID)
				g.Log().Warningf(ctx, "指令执行结果不存在: instruction_id=%s", res.instructionID)
			}
		}
	}

	g.Log().Infof(ctx, "批量获取指令执行结果完成: total=%d, success=%d, pending=%d, failed=%d",
		len(req.InstructionIDs), len(results), len(pendingIDs), len(failedIDs))

	return &v1.GetResultsRes{
		Results:               results,
		PendingInstructionIDs: pendingIDs,
		FailedInstructionIDs:  failedIDs,
	}, nil
}
