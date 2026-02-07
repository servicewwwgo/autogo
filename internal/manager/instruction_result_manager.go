// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 管理器使用读写锁保护内存中的数据结构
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
// 功能特性:
//   - 支持 HTTP 服务器等待结果和 WebSocket 服务器添加结果的异步通信模式
//   - 使用通道机制实现结果的异步通知，支持超时等待
//   - 支持为每个 instructionID 设置结果保存时间（TTL）
//   - 结果数据存储在内存中，使用 TTL 管理过期
//   - 每个 instructionID 只保存一个结果，新结果会覆盖旧结果
//
// 注意: waiters、resultTTL、结果均保留在内存中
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
// 初始化空的等待通道映射表、结果映射表和 TTL 配置映射表，返回的实例可以立即使用。
// 默认 TTL 为 30 分钟，结果数据存储在内存中，由 TTL 控制有效期。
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

// AddResult 添加指令执行结果
//
// 将每个 InstructionResult 单独存储到内存中，每个 instructionID 只保存一个结果（新结果会覆盖旧结果）。
// 每个结果使用它自己的 InstructionID 作为 key，分别存储和通知等待者。
// 结果存储在内存中，使用 TTL 自动管理过期。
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
// 首先检查是否已有结果，如果有则直接返回结果；如果没有，则创建等待通道并等待结果。
// 如果在超时时间内收到结果则返回结果，如果超时则返回错误。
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
// 如果结果存在且未过期则返回结果和 true，如果不存在或过期则返回 nil 和 false。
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
// 从内存中删除对应的结果和等待通道。
// 注意：不删除 TTL 配置，因为 TTL 配置是用户设置的，应该保留。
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
// 关闭所有等待通道，用于程序退出或重置时调用。
// 注意：结果由 TTL 过期，这里清理内存中的等待通道和结果。
// TTL 配置不会被清空，因为 TTL 配置是用户设置的，应该保留。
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
