// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
//
// 业务逻辑：统一管理应用程序中的各种资源状态（节点、指令结果、CDP结果、HTTP结果），
// 实现HTTP服务器和WebSocket服务器之间的异步通信，支持结果的存储、查询和超时等待机制。
//
// 实现方式：使用内存缓存（gcache）存储结果数据，使用通道（channel）实现异步通知机制，
// 使用读写锁（gmutex.RWMutex）保护并发访问，通过TTL机制自动管理数据过期。
//
// 注意事项：
//   - 所有数据存储在内存中，应用重启后数据会丢失
//   - 使用读写锁确保并发安全，读操作使用RLock，写操作使用Lock
//   - 通道无法序列化，waiters映射表必须保留在内存中
//   - 结果是一次性消费的，获取后会被删除，多个等待者只有第一个能获取到结果
//
// 相关代码：
//   - internal/service/manager.go - 全局服务管理，初始化所有管理器实例
//   - internal/websocket/server.go - WebSocket服务器通过管理器添加结果
//   - internal/logic/instruction/instruction.go - 指令执行逻辑，通过管理器等待结果
package manager

import (
	"context"
	"fmt"
	"time"

	"autogo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gmutex"
)

// InstructionResultManager 是指令执行结果管理器
//
// 业务逻辑：实现HTTP服务器和WebSocket服务器之间的异步通信，当HTTP服务器发送指令后，
// 需要等待WebSocket服务器返回执行结果，通过通道机制实现异步通知，避免HTTP请求长时间阻塞。
// 支持批量指令结果的处理，每个指令结果单独存储和通知。
//
// 实现方式：使用内存缓存（gcache）存储结果数据，使用通道（channel）实现等待者通知机制，
// 使用读写锁保护并发访问，通过TTL（默认15分钟）自动管理数据过期。每个指令结果使用自己的instructionID作为key。
//
// 注意事项：
//   - 每个instructionID只保存一个结果，新结果会覆盖旧结果
//   - 结果是一次性消费的，获取后会被删除，多个等待者只有第一个能获取到结果
//   - waiters映射表保留在内存中，因为通道无法序列化
//   - 支持批量添加结果，每个结果单独处理和通知
//   - 通道容量为1，理论上不会出现通道已满的情况，但代码中已做防护处理
//
// 相关代码：
//   - internal/service/manager.go - GetInstructionResultManager() 获取管理器实例
//   - internal/websocket/server.go - WebSocket服务器通过 AddResult() 添加结果
//   - internal/logic/instruction/instruction.go - 指令执行逻辑，通过 WaitResult() 等待结果
type InstructionResultManager struct {
	// results 存储指令ID到结果及过期时间的映射
	results *gcache.Cache
	// waiters 是等待通道映射表
	// key: instructionID（指令ID）
	// value: 等待单个指令结果的通道，当 HTTP 服务器等待结果时创建，WebSocket 服务器添加结果时通过通道通知等待者
	waiters map[string]chan *entity.InstructionResult

	// defaultTTL 是默认的结果保存时间
	// 当未为 instructionID 设置 TTL 时，使用此默认值
	defaultTTL time.Duration

	// mu 是读写锁，用于保护内存中的映射表的并发访问
	// 读操作使用 RLock，写操作使用 Lock
	mu gmutex.RWMutex
}

// NewInstructionResultManager 创建并返回一个新的指令执行结果管理器实例
//
// 业务逻辑：初始化指令结果管理器，为HTTP服务器和WebSocket服务器之间的异步通信做准备，
// 确保管理器在应用启动时即可使用，支持指令执行结果的存储和查询。
//
// 实现方式：创建空的等待通道映射表和内存缓存实例，设置默认TTL为15分钟，
// 返回的实例可以立即使用，无需额外配置。
//
// 注意事项：
//   - 默认TTL为15分钟，超过此时间未获取的结果会自动过期
//   - 所有数据存储在内存中，应用重启后数据会丢失
//   - 返回的实例是线程安全的，可以并发使用
//
// 相关代码：
//   - internal/service/manager.go - InitManagers() 函数调用此构造函数
//
// Returns:
//   - *InstructionResultManager: 新的指令执行结果管理器实例
func NewInstructionResultManager() *InstructionResultManager {
	return &InstructionResultManager{
		results:    gcache.New(),
		waiters:    make(map[string]chan *entity.InstructionResult),
		defaultTTL: 15 * time.Minute,
	}
}

// AddResult 添加指令执行结果（支持批量添加）
//
// 业务逻辑：当WebSocket服务器收到指令执行结果时，调用此方法将结果存储到管理器，
// 并通知正在等待结果的HTTP请求，实现异步结果传递，避免HTTP请求长时间阻塞。
// 支持批量添加多个指令结果，每个结果单独处理和通知。
//
// 实现方式：使用写锁保护并发访问，遍历结果列表，将每个结果单独存储到内存缓存（gcache）中，
// 使用每个结果的InstructionID作为key，设置TTL为15分钟。如果存在等待通道，通过select语句
// 非阻塞地发送结果到通道，通知等待者；发送成功后删除等待通道。
//
// 注意事项：
//   - 每个instructionID只保存一个结果，新结果会覆盖旧结果
//   - 如果结果列表为空，直接返回，不进行任何操作
//   - 如果某个结果缺少InstructionID，会跳过该结果并记录警告
//   - 如果通道已满，结果仍会保存到缓存中，等待者可通过GetResult获取
//   - 通道发送失败时会删除等待通道，避免泄漏
//   - 使用写锁确保并发安全，但会阻塞其他写操作
//
// 相关代码：
//   - internal/websocket/server.go - WebSocket服务器处理指令执行结果时调用此方法
//   - WaitResult() - HTTP服务器等待结果时创建等待通道
//
// Args:
//   - result: 包含指令执行结果的实体对象，每个结果使用自己的 InstructionID 作为 key
func (irm *InstructionResultManager) AddResult(ctx context.Context, result *entity.InstructionResults) {

	if len(result.Results) == 0 {
		g.Log().Warningf(ctx, "指令执行结果为空，无法添加")
		return
	}

	irm.mu.Lock()
	defer irm.mu.Unlock()

	// 将每个 InstructionResult 单独保存到内存，使用对应的 InstructionID
	// 如果同一个 instructionID 有多个结果，只保存最后一个
	for _, singleResult := range result.Results {
		// 使用每个结果自己的 InstructionID
		instructionID := singleResult.InstructionID

		if instructionID == "" {
			g.Log().Warningf(ctx, "指令执行结果缺少 InstructionID，跳过")
			continue
		}

		// 复制 singleResult 以便安全地传递指针
		resultCopy := singleResult

		irm.results.Set(ctx, instructionID, &resultCopy, irm.defaultTTL)

		// 如果有等待者，通知等待者
		if waiter, exists := irm.waiters[instructionID]; exists {
			select {
			case waiter <- &resultCopy:
				// 成功发送结果到等待通道
				// 通知后删除等待通道，因为每个结果只通知一次
				delete(irm.waiters, instructionID)
			default:
				// 通道已满，说明等待者可能已经超时或通道已关闭
				// 结果已保存到缓存，等待者可以通过 GetResult 获取
				// 删除等待通道，避免泄漏
				g.Log().Warningf(ctx, "等待通道已满，无法通知等待者: instruction_id=%s，结果已保存到缓存", instructionID)
				delete(irm.waiters, instructionID)
			}
		}
	}

	g.Log().Infof(ctx, "指令执行结果已添加: result_count=%d", len(result.Results))
}

// WaitResult 等待指令执行结果（带超时机制）
//
// 业务逻辑：当HTTP服务器发送指令后，需要等待WebSocket服务器返回执行结果，
// 通过此方法实现异步等待机制，避免HTTP请求长时间阻塞，提升系统并发处理能力。
//
// 实现方式：首先检查缓存中是否已有结果，如果有则直接返回并删除；如果没有，创建新的等待通道并注册到waiters映射表，
// 使用context.WithTimeout设置超时上下文，通过select语句等待通道接收结果或超时，超时后清理等待通道。
// 如果通道被关闭，会再次检查缓存中是否有结果（可能在通道关闭后结果才到达）。
//
// 注意事项：
//   - 结果是一次性消费的，获取后会被删除，确保每个结果只被使用一次
//   - 每个等待者都创建自己的通道，避免使用可能已关闭的旧通道
//   - 超时后会清理等待通道，避免内存泄漏
//   - 通道关闭时会收到nil，需要检查并返回错误
//   - 如果通道关闭后结果才到达，会再次检查缓存并返回结果
//
// 相关代码：
//   - internal/logic/instruction/instruction.go - 指令执行逻辑调用此方法等待结果
//   - AddResult() - WebSocket服务器通过此方法添加结果并通知等待者
//
// Args:
//   - instructionID: 指令ID，标识要等待的结果所属的指令
//   - timeout: 超时时间，如果在此时间内未收到结果，将返回超时错误
//
// Returns:
//   - *entity.InstructionResult: 单个指令执行结果（如果成功）
//   - error: 错误信息（如果超时或失败）
func (irm *InstructionResultManager) WaitResult(ctx context.Context, instructionID string, timeout time.Duration) (*entity.InstructionResult, error) {
	// 先检查是否已有结果，避免不必要的等待
	singleResult, exists := irm.GetResult(ctx, instructionID)

	if exists {
		irm.RemoveResult(ctx, instructionID)
		g.Log().Infof(ctx, "指令执行结果已存在: instruction_id=%s", instructionID)
		return singleResult, nil
	}

	// 创建等待通道（等待单个结果）
	// 每个等待者都创建自己的通道，避免使用可能已关闭的旧通道
	waiter := make(chan *entity.InstructionResult, 1)

	irm.mu.Lock()
	// 如果已有通道，说明之前的等待者可能已经超时，但我们仍然创建新通道
	// 这样可以避免使用可能已关闭的旧通道
	irm.waiters[instructionID] = waiter
	irm.mu.Unlock()

	// 设置超时上下文
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 等待单个结果或超时
	select {
	case singleResult, ok := <-waiter:
		// 检查通道是否已关闭
		if !ok {
			// 通道已关闭，可能是被 RemoveResult 关闭了
			// 再次检查结果是否存在（可能在通道关闭后结果才到达）
			if result, exists := irm.GetResult(ctx, instructionID); exists {
				irm.RemoveResult(ctx, instructionID)
				g.Log().Infof(ctx, "通道关闭后从缓存获取到指令执行结果: instruction_id=%s", instructionID)
				return result, nil
			}
			g.Log().Warningf(ctx, "等待通道已关闭: instruction_id=%s", instructionID)
			return nil, fmt.Errorf("等待通道已关闭: instruction_id=%s", instructionID)
		}
		if singleResult == nil {
			// 收到 nil，记录警告
			g.Log().Warningf(ctx, "收到nil结果: instruction_id=%s", instructionID)
			return nil, fmt.Errorf("收到nil结果: instruction_id=%s", instructionID)
		}
		// 收到单个结果，直接返回
		g.Log().Infof(ctx, "收到指令执行结果: instruction_id=%s", instructionID)
		return singleResult, nil
	case <-timeoutCtx.Done():
		// 超时，清理等待通道（只有当通道是我们创建的时才删除）
		irm.mu.Lock()
		// 检查通道是否还是我们创建的通道（可能已被 AddResult 删除）
		if currentWaiter, exists := irm.waiters[instructionID]; exists && currentWaiter == waiter {
			delete(irm.waiters, instructionID)
		}
		close(waiter) // 关闭通道，避免goroutine泄漏
		irm.mu.Unlock()
		g.Log().Warningf(ctx, "等待指令执行结果超时: instruction_id=%s, timeout=%v", instructionID, timeout)
		return nil, fmt.Errorf("等待指令执行结果超时: instruction_id=%s, timeout=%v", instructionID, timeout)
	}
}

// GetResult 获取指令执行结果（不等待，立即返回）
//
// 业务逻辑：提供同步查询接口，允许调用方立即检查结果是否存在，无需等待，
// 适用于结果可能已经到达的场景，或用于调试和监控目的。
//
// 实现方式：使用读锁保护并发访问，从内存缓存中查询结果，如果存在则进行类型断言并返回，
// 如果不存在或类型不匹配则返回false，不会删除结果数据。
//
// 注意事项：
//   - 此方法不会删除结果，结果仍然保留在缓存中，可以多次查询
//   - 使用读锁，不会阻塞其他读操作，但会阻塞写操作
//   - 如果结果已过期，会返回false
//   - 类型断言失败时返回false，不会panic
//
// 相关代码：
//   - WaitResult() - 等待结果前先调用此方法检查是否已有结果
//   - AddResult() - 添加结果后可通过此方法查询
//
// Args:
//   - instructionID: 指令ID，标识要查询的结果所属的指令
//
// Returns:
//   - *entity.InstructionResult: 单个指令执行结果（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (irm *InstructionResultManager) GetResult(ctx context.Context, instructionID string) (*entity.InstructionResult, bool) {
	irm.mu.RLock()
	defer irm.mu.RUnlock()

	entry, err := irm.results.Get(ctx, instructionID)

	if err != nil || entry == nil {
		return nil, false
	}

	result, ok := entry.Val().(*entity.InstructionResult)

	if !ok {
		return nil, false
	}

	g.Log().Infof(ctx, "从内存获取指令执行结果成功: instruction_id=%s", instructionID)
	return result, true
}

// RemoveResult 移除指定指令ID的指令执行结果
//
// 业务逻辑：清理已消费的结果数据，释放内存资源，同时关闭等待通道通知等待者结果已被移除，
// 用于结果一次性消费的场景，确保每个结果只被使用一次。
//
// 实现方式：使用写锁保护并发访问，从内存缓存中删除结果，如果存在等待通道则关闭通道并删除映射，
// 关闭通道会通知等待者（如果有），等待者会收到nil结果并返回错误。
//
// 注意事项：
//   - 关闭等待通道会通知所有等待者，等待者会收到nil结果
//   - 删除结果后，GetResult()会返回false
//   - 使用写锁，会阻塞其他读写操作
//   - 如果结果不存在，仍会尝试清理等待通道
//   - 删除失败时会记录错误日志，但不会返回错误
//
// 相关代码：
//   - WaitResult() - 获取结果后调用此方法删除结果，确保一次性消费
//
// Args:
//   - instructionID: 指令ID，标识要移除的结果所属的指令
func (irm *InstructionResultManager) RemoveResult(ctx context.Context, instructionID string) {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	_, err := irm.results.Remove(ctx, instructionID)

	if waiter, exists := irm.waiters[instructionID]; exists {
		close(waiter)
		delete(irm.waiters, instructionID)
	}

	if err != nil {
		g.Log().Errorf(ctx, "移除指令执行结果失败: instruction_id=%s, error=%v", instructionID, err)
		return
	}

	g.Log().Infof(ctx, "指令执行结果已移除: instruction_id=%s", instructionID)
}

// Cleanup 清理所有结果和等待通道
//
// 业务逻辑：在程序退出或重置时清理所有资源，关闭所有等待通道通知等待者程序即将退出，
// 清空所有结果数据，释放内存资源，确保优雅关闭。
//
// 实现方式：使用写锁保护并发访问，遍历所有等待通道并关闭，通知所有等待者（如果有），
// 清空内存缓存中的所有结果数据，确保资源完全释放。
//
// 注意事项：
//   - 关闭等待通道会通知所有等待者，等待者会收到nil结果
//   - 清空结果后，所有GetResult()调用都会返回false
//   - 此操作不可逆，调用后所有数据都会丢失
//   - 应在程序退出前调用，避免资源泄漏
//
// 相关代码：
//   - internal/cmd/cmd.go - 程序退出时调用此方法清理资源
func (irm *InstructionResultManager) Cleanup(ctx context.Context) {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	// 关闭所有等待通道，通知所有等待者（如果有）
	for key, waiter := range irm.waiters {
		close(waiter)
		delete(irm.waiters, key)
	}

	// 清空结果
	irm.results.Clear(ctx)

	g.Log().Infof(ctx, "指令执行结果管理器已清理")
}
