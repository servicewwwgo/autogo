// Package instruction 实现了指令执行相关的业务逻辑
//
// 业务逻辑：提供指令执行功能，允许通过HTTP API在远程节点上执行浏览器自动化指令列表，
// 支持页面操作、元素交互、数据提取等自动化操作，满足自动化测试、RPA、数据采集等场景需求。
//
// 实现方式：使用GoFrame框架的分层架构，逻辑层调用服务层获取节点管理器和WebSocket服务器，
// 通过WebSocket异步发送指令列表到节点，使用结果管理器并发等待所有指令的执行结果，实现高效的批量指令执行。
//
// 注意事项：
//   - 节点必须在线才能执行指令，否则返回错误
//   - 指令执行结果通过异步机制返回，默认超时时间为180秒（3分钟）
//   - 支持批量指令并发执行，所有指令结果会并发等待
//   - 如果指令没有InstructionID，会跳过等待结果
//   - 如果部分指令超时，会返回已完成的结果和未完成的指令ID列表
//
// 相关代码：
//   - internal/controller/instruction/instruction_v1.go - 控制器层调用逻辑层方法
//   - internal/service/manager.go - 服务层提供管理器实例
//   - internal/manager/instruction_result_manager.go - 指令结果管理器实现
//   - internal/websocket/server.go - WebSocket服务器处理指令执行
package instruction

import (
	"context"
	"fmt"
	"sync"
	"time"

	v1 "autogo/api/instruction/v1"
	"autogo/internal/consts"
	"autogo/internal/model/entity"
	"autogo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sInstruction 是指令逻辑实现结构体
//
// 业务逻辑：封装指令执行相关的所有业务逻辑方法，提供指令执行功能
//
// 实现方式：使用空结构体实现，所有方法都是值接收者，无需维护状态
//
// 注意事项：
//   - 结构体不包含任何字段，所有方法都是无状态的
//   - 通过New()函数创建实例，符合GoFrame框架的规范
type sInstruction struct{}

// New 创建并返回一个新的指令逻辑实例
//
// 业务逻辑：创建指令逻辑层的实例，供控制器层调用，实现依赖注入和实例管理
//
// 实现方式：返回sInstruction结构体的新实例
//
// 注意事项：
//   - 返回的实例是线程安全的，可以并发使用
//   - 每次调用都返回新实例，但实例之间没有区别
//
// Returns:
//   - *sInstruction: 指令逻辑实现对象，用于处理指令执行相关的业务逻辑
func New() *sInstruction {
	return &sInstruction{}
}

// Instruction 在指定节点上执行指令列表
//
// 业务逻辑：在远程节点上执行浏览器自动化指令列表，支持批量指令并发执行，
// 实现页面操作、元素交互、数据提取等自动化功能，满足自动化测试、RPA、数据采集等场景需求。
//
// 实现方式：首先验证节点是否在线，然后通过WebSocket异步发送指令列表到节点，
// 使用指令结果管理器并发等待所有指令的执行结果（默认超时180秒），通过goroutine和通道实现高效的批量结果收集。
//
// 注意事项：
//   - 节点必须在线，否则返回"节点不在线"错误
//   - 指令通过WebSocket异步发送，不阻塞HTTP请求
//   - 如果指令没有InstructionID，会跳过等待结果，直接返回成功
//   - 所有指令结果会并发等待，如果部分指令超时，会返回已完成的结果和未完成的指令ID列表
//   - 超时时间默认为180秒（3分钟），适用于大多数自动化操作场景
//   - 未完成的指令可以通过GetResult API继续获取结果
//
// 相关代码：
//   - internal/controller/instruction/instruction_v1.go - 控制器调用此方法处理API请求
//   - internal/manager/instruction_result_manager.go - WaitResult() 方法实现结果等待
//   - internal/websocket/server.go - SendToNode() 方法发送WebSocket消息
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 执行指令的请求参数，包含节点ID和指令列表
//
// Returns:
//   - res: 指令执行响应，包含执行结果列表和未完成的指令ID列表
//   - err: 错误信息（如果节点不在线、发送失败等）
func (s *sInstruction) Instruction(ctx context.Context, req *v1.InstructionReq) (res *v1.InstructionRes, err error) {
	g.Log().Infof(ctx, "开始执行指令: node_id=%s, instruction_count=%d", req.NodeID, len(req.Instructions))

	// 业务逻辑：从服务层获取节点管理器实例，用于验证节点在线状态
	// 实现方式：调用service.GetNodeManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	nodeManager := service.GetNodeManager()

	// 业务逻辑：检查节点是否在线，确保指令能够成功发送到节点
	// 实现方式：调用节点管理器的IsNodeOnline()方法检查节点状态
	// 注意事项：如果节点不在线，立即返回错误，避免后续无效操作
	if exists := nodeManager.IsNodeOnline(ctx, req.NodeID); !exists {
		g.Log().Errorf(ctx, "节点不在线: node_id=%s", req.NodeID)
		return nil, fmt.Errorf("节点不在线: node_id=%s", req.NodeID)
	} else {
		g.Log().Infof(ctx, "节点在线检查通过: node_id=%s", req.NodeID)
	}

	// 业务逻辑：从服务层获取WebSocket服务器实例，用于发送指令到节点
	// 实现方式：调用service.GetWebSocketServer()获取全局单例实例
	// 注意事项：WebSocket连接在节点注册时建立，如果节点断开连接，发送会失败
	wsServer := service.GetWebSocketServer()

	// 业务逻辑：构建WebSocket指令消息，封装指令列表数据以便节点识别和处理
	// 实现方式：创建WSInstructionsMessage结构体，设置消息类型为Instructions，保持原始JSON格式
	// 注意事项：消息类型必须为consts.MsgTypeInstructions，节点根据此类型路由到指令处理器
	// 使用原始JSON数据发送，保持指令的完整结构（包括具体类型的字段）
	instructionsMsg := entity.WSInstructionsMessage{
		Type: consts.MsgTypeInstructions, // 消息类型为指令消息
		Data: req.Instructions,           // 指令列表数据（json.RawMessage数组，保持原始格式）
	}

	// 业务逻辑：通过WebSocket发送指令消息到指定节点，实现异步指令下发
	// 实现方式：调用WebSocket服务器的SendToNode()方法，根据节点ID查找连接并发送消息
	// 注意事项：如果节点断开连接或发送失败，返回错误并终止流程
	if err := wsServer.SendToNode(ctx, req.NodeID, instructionsMsg); err != nil {
		g.Log().Errorf(ctx, "发送指令失败: node_id=%s, error=%v", req.NodeID, err)
		return nil, err
	}

	g.Log().Infof(ctx, "指令已发送: node_id=%s, instruction_count=%d", req.NodeID, len(req.Instructions))

	// 业务逻辑：从服务层获取指令结果管理器实例，用于等待指令执行结果
	// 实现方式：调用service.GetInstructionResultManager()获取全局单例实例
	// 注意事项：结果管理器负责管理HTTP请求与WebSocket响应之间的异步通信
	instructionResultManager := service.GetInstructionResultManager()
	// 业务逻辑：设置超时时间，避免HTTP请求无限期等待，提升系统稳定性
	// 实现方式：设置默认超时时间为180秒（3分钟），适用于大多数自动化操作场景
	// 注意事项：超时时间应该根据指令的复杂度调整，简单指令可以缩短超时时间
	timeout := 180 * time.Second

	g.Log().Infof(ctx, "开始等待指令执行结果: node_id=%s, instruction_count=%d, timeout=%v", req.NodeID, len(req.Instructions), timeout)

	// 业务逻辑：收集所有指令的ID，用于后续等待结果
	// 实现方式：遍历指令列表，提取有效的InstructionID
	// 注意事项：只有包含InstructionID的指令才会等待结果，没有ID的指令会跳过
	instructionIDs := make([]string, 0, len(req.Instructions))

	for _, instruction := range req.Instructions {
		if instruction.InstructionID != "" {
			instructionIDs = append(instructionIDs, instruction.InstructionID)
		}
	}

	// 业务逻辑：如果没有指令ID，直接返回成功，避免不必要的等待
	// 实现方式：检查指令ID列表是否为空，如果为空则立即返回成功响应
	// 注意事项：这种情况适用于不需要返回结果的指令，如日志记录、状态更新等
	if len(instructionIDs) == 0 {
		g.Log().Warningf(ctx, "指令列表中没有有效的指令ID，跳过等待结果")
		return &v1.InstructionRes{
			Success: true,
			Message: "指令已成功下发（无指令ID，跳过等待结果）",
		}, nil
	}

	// 业务逻辑：创建超时上下文，控制整体等待时间，避免无限期等待
	// 实现方式：使用context.WithTimeout创建带超时的上下文，超时后自动取消
	// 注意事项：超时后主循环会退出，但goroutine会继续运行直到完成
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 业务逻辑：创建结果收集通道，用于接收所有指令的执行结果
	// 实现方式：使用带缓冲的通道，容量等于指令数量，避免阻塞
	// 注意事项：通道容量设置为指令数量，确保所有结果都能被接收
	resultChan := make(chan struct {
		instructionID string
		result        *entity.InstructionResult
		err           error
	}, len(instructionIDs))

	// 业务逻辑：使用WaitGroup确保所有WaitResult调用完成，避免goroutine泄漏
	// 实现方式：创建WaitGroup，为每个指令ID添加一个等待任务
	// 注意事项：WaitGroup确保所有goroutine完成后再关闭通道
	var wg sync.WaitGroup
	wg.Add(len(instructionIDs))

	// 业务逻辑：并发执行所有WaitResult调用，提升批量指令执行效率
	// 实现方式：为每个指令ID启动一个goroutine，并发等待结果
	// 注意事项：每个goroutine独立等待结果，互不影响，提升并发性能
	for _, instructionID := range instructionIDs {
		go func(id string) {
			defer wg.Done()

			// 业务逻辑：等待指令执行结果，实现异步结果获取
			// 实现方式：调用结果管理器的WaitResult()方法，使用通道机制等待结果或超时
			// 注意事项：WaitResult内部有自己的超时机制，如果超时会返回错误
			result, err := instructionResultManager.WaitResult(ctx, id, timeout)

			// 业务逻辑：尝试发送结果到通道，通知主循环结果已到达
			// 实现方式：使用select语句非阻塞发送，如果主循环已超时则尝试非阻塞发送
			// 注意事项：如果通道已满或已关闭，丢弃结果（用户可以通过GetResult API获取）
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

	// 业务逻辑：启动goroutine等待所有WaitResult完成，然后关闭通道
	// 实现方式：在独立goroutine中调用WaitGroup.Wait()，完成后关闭通道
	// 注意事项：安全关闭通道，确保此时所有goroutine都已完成，不会再有发送操作
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 业务逻辑：收集结果，统计已完成的指令和未完成的指令
	// 实现方式：从通道接收结果，直到通道关闭或超时，记录成功和失败的结果
	// 注意事项：无论成功还是失败，都标记为已完成，避免重复处理
	results := make([]entity.InstructionResult, 0)
	completedIDs := make(map[string]bool)

	// 业务逻辑：从通道接收结果，直到通道关闭或超时
	// 实现方式：使用select语句监听通道和超时上下文，处理结果或超时情况
	// 注意事项：如果已收到所有结果，提前退出，提升效率
	for {
		select {
		case res, ok := <-resultChan:
			if !ok {
				// 通道已关闭，所有WaitResult调用都已完成
				goto done
			}

			// 业务逻辑：无论成功还是失败，都标记为已完成，避免重复处理
			// 实现方式：将指令ID添加到completedIDs映射表中
			// 注意事项：使用映射表快速查找，避免重复处理
			completedIDs[res.instructionID] = true

			if res.err == nil && res.result != nil {
				// 业务逻辑：成功收到结果，添加到结果列表
				// 实现方式：将结果追加到results切片中
				// 注意事项：只添加成功的结果，失败的结果不添加到列表但标记为已完成
				results = append(results, *res.result)
				g.Log().Infof(ctx, "收到指令执行结果: instruction_id=%s, success=%v", res.instructionID, res.result.Success)
			} else {
				// 业务逻辑：等待失败（可能是超时），记录警告日志
				// 实现方式：记录警告日志，不添加到结果列表
				// 注意事项：失败的结果不会添加到results列表，但会标记为已完成
				g.Log().Warningf(ctx, "等待指令执行结果失败: instruction_id=%s, error=%v", res.instructionID, res.err)
			}

			// 业务逻辑：如果已收到所有结果，提前退出，提升效率
			// 实现方式：检查completedIDs的数量是否等于指令数量
			// 注意事项：提前退出可以避免不必要的等待，提升响应速度
			if len(completedIDs) >= len(instructionIDs) {
				goto done
			}

		case <-timeoutCtx.Done():
			// 业务逻辑：超时，停止等待，返回已收集的结果
			// 实现方式：超时后退出循环，WaitGroup中的goroutine会继续运行直到完成
			// 注意事项：超时后主循环退出，但goroutine会继续运行，结果可能稍后到达
			g.Log().Warningf(ctx, "等待指令执行结果超时: node_id=%s, received=%d, total=%d", req.NodeID, len(completedIDs), len(instructionIDs))
			goto done
		}
	}

done:
	// 业务逻辑：收集未完成的指令ID，供调用方后续查询
	// 实现方式：遍历所有指令ID，找出未在completedIDs中的ID
	// 注意事项：未完成的指令可以通过GetResult API继续获取结果
	pendingIDs := make([]string, 0)
	for _, instructionID := range instructionIDs {
		if !completedIDs[instructionID] {
			pendingIDs = append(pendingIDs, instructionID)
		}
	}

	// 业务逻辑：构建响应消息，告知调用方执行情况和未完成的指令
	// 实现方式：格式化消息字符串，包含已完成和未完成的指令数量
	// 注意事项：消息应该清晰说明执行状态，便于调用方了解情况
	message := fmt.Sprintf("指令已成功下发，已收到 %d/%d 个结果", len(results), len(instructionIDs))

	if len(pendingIDs) > 0 {
		message += fmt.Sprintf("，%d 个指令结果未完成，可通过GetResult API继续获取", len(pendingIDs))
	}

	g.Log().Infof(ctx, "指令执行结果收集完成: node_id=%s, received=%d, pending=%d", req.NodeID, len(results), len(pendingIDs))

	// 业务逻辑：返回指令执行响应，包含执行结果列表和未完成的指令ID列表
	// 实现方式：构建InstructionRes响应对象，包含Success、Message、Results和PendingInstructionIDs
	// 注意事项：响应格式符合API规范，调用方可以根据PendingInstructionIDs继续查询未完成的指令
	return &v1.InstructionRes{
		Success:               true,
		Message:               message,
		Results:               results,
		PendingInstructionIDs: pendingIDs,
	}, nil
}

// GetResult 根据指令ID获取指令执行结果
//
// 业务逻辑：提供指令执行结果查询功能，允许调用方根据指令ID查询执行结果，
// 支持在批量指令执行后查询未完成的指令结果，或用于结果重试和结果查询场景。
//
// 实现方式：从服务层获取指令结果管理器实例，调用WaitResult()方法查询结果，
// WaitResult内部会先检查结果是否存在，存在则直接返回，不存在则等待（默认超时5分钟）。
//
// 注意事项：
//   - 如果结果已存在，会立即返回，不会等待
//   - 如果结果不存在，会等待结果返回，最多等待5分钟
//   - 结果是一次性消费的，获取后会被删除
//   - 如果等待超时，会返回错误，调用方可以稍后重试
//   - 适用于查询未完成的指令结果，或用于结果重试场景
//
// 相关代码：
//   - internal/controller/instruction/instruction_v1.go - 控制器调用此方法处理API请求
//   - internal/manager/instruction_result_manager.go - WaitResult() 方法实现结果查询和等待
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 获取结果的请求参数，包含指令ID
//
// Returns:
//   - *v1.GetResultRes: 指令执行结果响应，包含指令执行结果
//   - error: 错误信息（如果结果不存在或等待超时）
func (s *sInstruction) GetResult(ctx context.Context, req *v1.GetResultReq) (*v1.GetResultRes, error) {
	g.Log().Infof(ctx, "开始获取指令执行结果: instruction_id=%s", req.InstructionID)

	// 业务逻辑：从服务层获取指令结果管理器实例，用于查询结果
	// 实现方式：调用service.GetInstructionResultManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	instructionResultManager := service.GetInstructionResultManager()

	// 业务逻辑：设置超时时间，避免HTTP请求无限期等待，提升系统稳定性
	// 实现方式：设置默认超时时间为5分钟（300秒），适用于大多数场景
	// 注意事项：超时时间应该根据指令的复杂度调整，简单指令可以缩短超时时间
	defaultTimeout := 300 * time.Second

	// 业务逻辑：等待指令执行结果，实现结果查询和等待功能
	// 实现方式：调用结果管理器的WaitResult()方法，内部会先检查结果是否存在
	// 注意事项：如果结果已存在，会立即返回；如果不存在，会等待结果返回或超时
	result, err := instructionResultManager.WaitResult(ctx, req.InstructionID, defaultTimeout)

	if err != nil {
		// 业务逻辑：处理获取结果失败的情况，记录警告日志并返回错误
		// 实现方式：等待结果失败可能是超时或结果不存在，返回错误给调用方
		// 注意事项：错误信息包含失败原因，调用方可以根据错误类型进行重试或提示用户
		g.Log().Warningf(ctx, "获取指令执行结果失败: instruction_id=%s, error=%v", req.InstructionID, err)
		return nil, err
	}

	g.Log().Infof(ctx, "获取指令执行结果成功: instruction_id=%s, success=%v", req.InstructionID, result.Success)

	// 业务逻辑：返回指令执行结果响应，包含执行结果供调用方使用
	// 实现方式：构建GetResultRes响应对象，包含InstructionResult结果数据
	// 注意事项：响应格式符合API规范，包含Success、Data等字段
	return &v1.GetResultRes{InstructionResult: *result}, nil
}
