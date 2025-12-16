// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 管理器使用读写锁保护内存中的数据结构，Redis 操作本身是线程安全的
package manager

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	// redisKeyPrefix 是 Redis key 的前缀，用于存储指令执行结果
	// 格式: "instruction:result:{instructionID}" (Redis String，每个 instructionID 只保存一个 InstructionResult)
	redisKeyPrefix = "instruction:result:"
)

// InstructionResultManager 是指令执行结果管理器
//
// 功能特性:
//   - 支持 HTTP 服务器等待结果和 WebSocket 服务器添加结果的异步通信模式
//   - 使用通道机制实现结果的异步通知，支持超时等待
//   - 支持为每个 instructionID 设置结果保存时间（TTL）
//   - 结果数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期
//   - 每个 instructionID 只保存一个结果，新结果会覆盖旧结果
//
// 注意: waiters 和 resultTTL 保留在内存中，因为通道无法序列化，TTL 配置用于设置 Redis key 的过期时间
type InstructionResultManager struct {
	// waiters 是等待通道映射表
	// key: instructionID（指令ID）
	// value: 等待单个指令结果的通道，当 HTTP 服务器等待结果时创建，WebSocket 服务器添加结果时通过通道通知等待者
	waiters map[string]chan *entity.InstructionResult

	// resultTTL 是结果过期时间配置映射表
	// key: instructionID（指令ID）
	// value: 过期时间（TTL），用于设置 Redis key 的过期时间，如果未设置则使用 defaultTTL
	resultTTL map[string]time.Duration

	// defaultTTL 是默认的结果保存时间
	// 当未为 instructionID 设置 TTL 时，使用此默认值
	defaultTTL time.Duration

	// mu 是读写锁，用于保护内存中的 waiters 和 resultTTL 映射表的并发访问
	// Redis 操作本身是线程安全的，不需要锁保护
	// 读操作使用 RLock，写操作使用 Lock
	mu sync.RWMutex
}

// NewInstructionResultManager 创建并返回一个新的指令执行结果管理器实例
//
// 初始化空的等待通道映射表和 TTL 配置映射表，返回的实例可以立即使用。
// 默认 TTL 为 30 分钟，结果数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期。
//
// Returns:
//   - *InstructionResultManager: 新的指令执行结果管理器实例
func NewInstructionResultManager() *InstructionResultManager {
	return &InstructionResultManager{
		waiters:    make(map[string]chan *entity.InstructionResult),
		resultTTL:  make(map[string]time.Duration),
		defaultTTL: 30 * time.Minute,
	}
}

// AddResult 添加指令执行结果
//
// 将每个 InstructionResult 单独存储到 Redis 中，每个 instructionID 只保存一个结果（新结果会覆盖旧结果）。
// 每个结果使用它自己的 InstructionID 作为 key，分别存储和通知等待者。
// 结果存储到 Redis 中，使用 Redis TTL 功能自动管理过期。
//
// Args:
//   - result: 包含指令执行结果的实体对象，每个结果使用自己的 InstructionID 作为 key
func (irm *InstructionResultManager) AddResult(result *entity.InstructionResults) {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	if len(result.Results) == 0 {
		g.Log().Warningf(irm.getCtx(), "指令执行结果为空，无法添加")
		return
	}

	// 将每个 InstructionResult 单独保存到 Redis，使用对应的 InstructionID
	// 如果同一个 instructionID 有多个结果，只保存最后一个
	for _, singleResult := range result.Results {
		// 使用每个结果自己的 InstructionID
		instructionID := singleResult.InstructionID

		if instructionID == "" {
			g.Log().Warningf(irm.getCtx(), "指令执行结果缺少 InstructionID，跳过")
			continue
		}

		// 获取该 instructionID 的 TTL 配置，如果未配置则使用默认 TTL
		ttl, ttlExists := irm.resultTTL[instructionID]

		if !ttlExists {
			ttl = irm.defaultTTL
		}

		// 复制 singleResult 以便安全地传递指针
		resultCopy := singleResult

		// 保存到 Redis（每个 instructionID 只保存一个结果，新结果会覆盖旧结果）
		if err := irm.saveResultToRedis(instructionID, &resultCopy, ttl); err != nil {
			g.Log().Errorf(irm.getCtx(), "保存指令执行结果到 Redis 失败: instruction_id=%s, error=%v", instructionID, err)
			continue
		}

		// 如果有等待者，通知等待者
		if waiter, exists := irm.waiters[instructionID]; exists {
			select {
			case waiter <- &resultCopy:
				// 成功发送结果到等待通道
				// 通知后删除等待通道，因为每个结果只通知一次
				delete(irm.waiters, instructionID)
			default:
				// 通道已满，记录警告（这种情况理论上不应该发生，因为通道容量为1）
				g.Log().Warningf(irm.getCtx(), "等待通道已满，无法通知等待者: instruction_id=%s", instructionID)
			}
		}
	}

	g.Log().Infof(irm.getCtx(), "指令执行结果已添加: result_count=%d", len(result.Results))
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
func (irm *InstructionResultManager) WaitResult(instructionID string, timeout time.Duration) (*entity.InstructionResult, error) {
	// 先检查是否已有结果，避免不必要的等待
	singleResult, exists := irm.GetResult(instructionID)

	if exists {
		// 从 Redis 中移除这个结果
		irm.RemoveResult(instructionID)
		g.Log().Infof(irm.getCtx(), "指令执行结果已存在: instruction_id=%s", instructionID)
		return singleResult, nil
	}

	// 创建等待通道（等待单个结果）
	irm.mu.Lock()
	waiter, exists := irm.waiters[instructionID]
	if !exists {
		waiter = make(chan *entity.InstructionResult, 1)
		irm.waiters[instructionID] = waiter
	}
	irm.mu.Unlock()

	// 设置超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 等待单个结果或超时
	select {
	case singleResult := <-waiter:
		// 收到单个结果，直接返回
		g.Log().Infof(irm.getCtx(), "收到指令执行结果: instruction_id=%s", instructionID)
		return singleResult, nil
	case <-ctx.Done():
		// 超时，清理等待通道并返回错误
		irm.mu.Lock()
		delete(irm.waiters, instructionID)
		irm.mu.Unlock()
		g.Log().Warningf(irm.getCtx(), "等待指令执行结果超时: instruction_id=%s, timeout=%v", instructionID, timeout)
		return nil, fmt.Errorf("等待指令执行结果超时: instruction_id=%s", instructionID)
	}
}

// GetResult 获取指令执行结果（不等待，立即返回）
//
// 如果结果存在则返回结果和 true，如果不存在则返回 nil 和 false。
// 注意：此方法只访问 Redis，不需要锁保护。
//
// Args:
//   - instructionID: 指令ID，标识要查询的结果所属的指令
//
// Returns:
//   - *entity.InstructionResult: 单个指令执行结果（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (irm *InstructionResultManager) GetResult(instructionID string) (*entity.InstructionResult, bool) {
	// 从 Redis 获取结果（Redis 本身是线程安全的，不需要锁）
	result, err := irm.getResultFromRedis(instructionID)

	if err != nil {
		return nil, false
	}

	return result, true
}

// RemoveResult 移除指定指令ID的指令执行结果
//
// 从 Redis 中删除对应的 key。
// 注意：不删除 TTL 配置，因为 TTL 配置是用户设置的，应该保留。
// 注意：此方法只访问 Redis，不需要锁保护。
//
// Args:
//   - instructionID: 指令ID，标识要移除的结果所属的指令
func (irm *InstructionResultManager) RemoveResult(instructionID string) {
	redisKey := redisKeyPrefix + instructionID
	ctx := irm.getCtx()

	// 从 Redis 删除对应的 key（Redis 本身是线程安全的，不需要锁）
	_, err := g.Redis().Del(ctx, redisKey)

	if err != nil {
		g.Log().Errorf(ctx, "从 Redis 删除指令执行结果失败: instruction_id=%s, error=%v", instructionID, err)
	} else {
		g.Log().Infof(ctx, "指令执行结果已移除: instruction_id=%s", instructionID)
	}
}

// SetResultTTL 为指定的 instructionID 设置指令执行结果的保存时间（TTL）
//
// 如果结果保存时间超过 TTL，将自动被 Redis 清理。
//
// Args:
//   - instructionID: 指令ID
//   - ttl: 结果保存时间，超过此时间的结果将被自动删除
func (irm *InstructionResultManager) SetResultTTL(instructionID string, ttl time.Duration) {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	irm.resultTTL[instructionID] = ttl
	g.Log().Infof(irm.getCtx(), "已设置指令执行结果TTL: instruction_id=%s, ttl=%v", instructionID, ttl)
}

// GetResultTTL 获取指定的 instructionID 的指令执行结果保存时间（TTL）
//
// 如果未设置，返回默认 TTL。
//
// Args:
//   - instructionID: 指令ID
//
// Returns:
//   - time.Duration: 结果保存时间
func (irm *InstructionResultManager) GetResultTTL(instructionID string) time.Duration {
	irm.mu.RLock()
	defer irm.mu.RUnlock()

	if ttl, exists := irm.resultTTL[instructionID]; exists {
		return ttl
	}
	return irm.defaultTTL
}

// Cleanup 清理所有结果和等待通道
//
// 关闭所有等待通道，用于程序退出或重置时调用。
// 注意：Redis 中的数据会通过 TTL 自动过期，这里只清理内存中的等待通道。
// TTL 配置不会被清空，因为 TTL 配置是用户设置的，应该保留。
func (irm *InstructionResultManager) Cleanup() {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	// 关闭所有等待通道，通知所有等待者（如果有）
	for key, waiter := range irm.waiters {
		close(waiter)
		delete(irm.waiters, key)
	}

	g.Log().Infof(irm.getCtx(), "指令执行结果管理器已清理")
}

// getCtx 获取上下文对象，用于日志记录
//
// Returns:
//   - context.Context: 后台上下文，供日志记录函数使用
func (irm *InstructionResultManager) getCtx() context.Context {
	return context.Background()
}

// saveResultToRedis 将单个指令执行结果保存到 Redis
//
// 将单个 InstructionResult 序列化为 JSON 格式，使用 SET 命令保存到 Redis。
// 每个 instructionID 只保存一个结果，新结果会覆盖旧结果。
// 使用 EXPIRE 命令为 key 设置过期时间。
//
// Args:
//   - instructionID: 指令ID
//   - result: 单个指令执行结果
//   - ttl: 过期时间（Duration 类型，会自动转换为秒数）
//
// Returns:
//   - error: 如果保存失败则返回错误
func (irm *InstructionResultManager) saveResultToRedis(instructionID string, result *entity.InstructionResult, ttl time.Duration) error {
	ctx := irm.getCtx()

	redisKey := redisKeyPrefix + instructionID

	// 序列化为 JSON
	jsonData, err := json.Marshal(result)

	if err != nil {
		return fmt.Errorf("序列化指令执行结果失败: %v", err)
	}

	// 保存到 Redis（SET 命令，新结果会覆盖旧结果）
	_, err = g.Redis().Set(ctx, redisKey, string(jsonData))

	if err != nil {
		return fmt.Errorf("保存到 Redis 失败: %v", err)
	}

	// 设置过期时间（EXPIRE）
	_, err = g.Redis().Do(ctx, "EXPIRE", redisKey, int64(ttl.Seconds()))

	if err != nil {
		// 过期时间设置失败不影响数据存储，只记录警告
		g.Log().Warningf(ctx, "设置 Redis key 过期时间失败: instruction_id=%s, error=%v", instructionID, err)
	}

	return nil
}

// getResultFromRedis 从 Redis 获取指令执行结果
//
// 从 Redis 中读取指定 instructionID 的结果，每个 instructionID 只保存一个 InstructionResult JSON 对象，
// 反序列化后返回单个 InstructionResult 对象。
//
// Args:
//   - instructionID: 指令ID
//
// Returns:
//   - *entity.InstructionResult: 单个指令执行结果
//   - error: 如果获取失败或结果不存在则返回错误
func (irm *InstructionResultManager) getResultFromRedis(instructionID string) (*entity.InstructionResult, error) {
	ctx := irm.getCtx()
	redisKey := redisKeyPrefix + instructionID

	// 从 Redis 获取值（GET 命令）
	val, err := g.Redis().Get(ctx, redisKey)

	if err != nil {
		return nil, fmt.Errorf("从 Redis 获取失败: %v", err)
	}

	if val == nil || val.IsEmpty() {
		return nil, fmt.Errorf("结果不存在")
	}

	// 获取字符串值
	valStr := val.String()

	if valStr == "" {
		return nil, fmt.Errorf("结果不存在")
	}

	// 反序列化为 InstructionResult
	var singleResult entity.InstructionResult

	if err := json.Unmarshal([]byte(valStr), &singleResult); err != nil {
		return nil, fmt.Errorf("反序列化指令执行结果失败: instruction_id=%s, error=%v", instructionID, err)
	}

	return &singleResult, nil
}
