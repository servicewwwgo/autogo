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
	// cdpRedisKeyPrefix 是 Redis key 的前缀，用于存储CDP命令执行结果
	// 格式: "cdp:result:{id}" (Redis String，每个 id 只保存一个 CDPResult)
	cdpRedisKeyPrefix = "cdp:result:"
)

// CDPResultManager 是CDP执行结果管理器，负责管理Chrome DevTools Protocol命令执行结果
//
// 功能特性:
//   - 支持 HTTP 服务器等待结果和 WebSocket 服务器添加结果的异步通信模式
//   - 使用通道机制实现结果的异步通知，支持超时等待
//   - 结果数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期
//   - 每个 id 只保存一个结果，新结果会覆盖旧结果
//
// 注意: waiters 保留在内存中，因为通道无法序列化
type CDPResultManager struct {
	// waiters 是等待通道映射表
	// key: id（命令ID）
	// value: 等待CDP命令结果的通道，当 HTTP 服务器等待结果时创建，WebSocket 服务器添加结果时通过通道通知等待者
	waiters map[string]chan *entity.CDPResult

	// defaultTTL 是默认的结果保存时间
	// 当结果保存到 Redis 时，会使用此默认 TTL 设置过期时间
	defaultTTL time.Duration

	// mu 是读写锁，用于保护内存中的 waiters 映射表的并发访问
	// Redis 操作本身是线程安全的，不需要锁保护
	mu sync.RWMutex
}

// NewCDPResultManager 创建并返回一个新的CDP执行结果管理器实例
//
// 初始化空的等待通道映射表，返回的实例可以立即使用。
// 默认 TTL 为 30 分钟，结果数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期。
//
// Returns:
//   - *CDPResultManager: 新的CDP执行结果管理器实例
func NewCDPResultManager() *CDPResultManager {
	return &CDPResultManager{
		waiters:    make(map[string]chan *entity.CDPResult),
		defaultTTL: 30 * time.Minute,
	}
}

// AddResult 添加CDP命令执行结果
//
// 将结果存储到 Redis 中，每个 id 只保存一个结果（新结果会覆盖旧结果）。
// 如果有等待者，则通过通道通知等待者。
//
// Args:
//   - id: 命令ID，标识结果所属的CDP命令
//   - result: 包含CDP命令执行结果的实体对象
func (crm *CDPResultManager) AddResult(id string, result *entity.CDPResult) {
	crm.mu.Lock()
	defer crm.mu.Unlock()

	// 保存到 Redis（每个 id 只保存一个结果，新结果会覆盖旧结果）
	if err := crm.saveResultToRedis(id, result, crm.defaultTTL); err != nil {
		g.Log().Errorf(crm.getCtx(), "保存CDP执行结果到 Redis 失败: id=%s, error=%v", id, err)
	} else {
		g.Log().Infof(crm.getCtx(), "CDP执行结果已添加: id=%s, success=%v", id, result.Success)
	}

	// 如果有等待者，通知等待者
	if waiter, exists := crm.waiters[id]; exists {
		select {
		case waiter <- result:
			// 成功发送结果到等待通道，通知后删除等待通道
			delete(crm.waiters, id)
		default:
			// 通道已满，记录警告（这种情况理论上不应该发生，因为通道容量为1）
			g.Log().Warningf(crm.getCtx(), "等待通道已满，无法通知等待者: id=%s", id)
		}
	}
}

// WaitResult 等待CDP命令执行结果（带超时机制）
//
// 首先检查是否已有结果，如果有则直接返回结果；如果没有，则创建等待通道并等待结果。
// 如果在超时时间内收到结果则返回结果，如果超时则返回错误。
//
// Args:
//   - id: 命令ID，标识要等待的结果所属的CDP命令
//   - timeout: 超时时间，如果在此时间内未收到结果，将返回超时错误
//
// Returns:
//   - *entity.CDPResult: CDP执行结果（如果成功）
//   - error: 错误信息（如果超时或失败）
func (crm *CDPResultManager) WaitResult(id string, timeout time.Duration) (*entity.CDPResult, error) {
	// 先检查是否已有结果，避免不必要的等待
	result, exists := crm.GetResult(id)

	if exists {
		crm.RemoveResult(id)
		g.Log().Infof(crm.getCtx(), "CDP执行结果已存在: id=%s", id)
		return result, nil
	}

	// 创建等待通道
	crm.mu.Lock()
	waiter, exists := crm.waiters[id]
	if !exists {
		waiter = make(chan *entity.CDPResult, 1)
		crm.waiters[id] = waiter
	}
	crm.mu.Unlock()

	// 设置超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 等待结果或超时
	select {
	case result := <-waiter:
		g.Log().Infof(crm.getCtx(), "收到CDP执行结果: id=%s, success=%v", id, result.Success)
		return result, nil
	case <-ctx.Done():
		// 超时，清理等待通道并返回错误
		crm.mu.Lock()
		delete(crm.waiters, id)
		crm.mu.Unlock()
		g.Log().Warningf(crm.getCtx(), "等待CDP执行结果超时: id=%s, timeout=%v", id, timeout)
		return nil, fmt.Errorf("等待CDP执行结果超时: id=%s", id)
	}
}

// GetResult 获取CDP命令执行结果（不等待，立即返回）
//
// 如果结果存在则返回结果和 true，如果不存在则返回 nil 和 false。
//
// Args:
//   - id: 命令ID，标识要查询的结果所属的CDP命令
//
// Returns:
//   - *entity.CDPResult: CDP执行结果（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (crm *CDPResultManager) GetResult(id string) (*entity.CDPResult, bool) {
	result, err := crm.getResultFromRedis(id)
	if err != nil {
		return nil, false
	}
	return result, true
}

// RemoveResult 移除指定命令ID的CDP执行结果
//
// 从 Redis 中删除对应的 key。
//
// Args:
//   - id: 命令ID，标识要移除的结果所属的CDP命令
func (crm *CDPResultManager) RemoveResult(id string) {
	redisKey := cdpRedisKeyPrefix + id
	ctx := crm.getCtx()

	_, err := g.Redis().Del(ctx, redisKey)
	if err != nil {
		g.Log().Errorf(ctx, "从 Redis 删除CDP执行结果失败: id=%s, error=%v", id, err)
	} else {
		g.Log().Infof(ctx, "CDP执行结果已移除: id=%s", id)
	}
}

// Cleanup 清理所有等待通道
//
// 关闭所有等待通道，用于程序退出或重置时调用。
// 注意：Redis 中的数据会通过 TTL 自动过期，这里只清理内存中的等待通道。
func (crm *CDPResultManager) Cleanup() {
	crm.mu.Lock()
	defer crm.mu.Unlock()

	// 关闭所有等待通道，通知所有等待者（如果有）
	for key, waiter := range crm.waiters {
		close(waiter)
		delete(crm.waiters, key)
	}

	g.Log().Infof(crm.getCtx(), "CDP执行结果管理器已清理")
}

// getCtx 获取上下文对象，用于日志记录
func (crm *CDPResultManager) getCtx() context.Context {
	return context.Background()
}

// saveResultToRedis 将单个CDP执行结果保存到 Redis
//
// 将单个 CDPResult 序列化为 JSON 格式，使用 SET 命令保存到 Redis。
// 每个 id 只保存一个结果，新结果会覆盖旧结果。
// 使用 EXPIRE 命令为 key 设置过期时间。
//
// Args:
//   - id: 命令ID
//   - result: 单个CDP执行结果
//   - ttl: 过期时间（Duration 类型，会自动转换为秒数）
//
// Returns:
//   - error: 如果保存失败则返回错误
func (crm *CDPResultManager) saveResultToRedis(id string, result *entity.CDPResult, ttl time.Duration) error {
	ctx := crm.getCtx()
	redisKey := cdpRedisKeyPrefix + id

	// 序列化为 JSON
	jsonData, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("序列化CDP执行结果失败: %v", err)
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
		g.Log().Warningf(ctx, "设置 Redis key 过期时间失败: id=%s, error=%v", id, err)
	}

	return nil
}

// getResultFromRedis 从 Redis 获取CDP执行结果
//
// 从 Redis 中读取指定 id 的结果，每个 id 只保存一个 CDPResult JSON 对象，
// 反序列化后返回单个 CDPResult 对象。
//
// Args:
//   - id: 命令ID
//
// Returns:
//   - *entity.CDPResult: 单个CDP执行结果
//   - error: 如果获取失败或结果不存在则返回错误
func (crm *CDPResultManager) getResultFromRedis(id string) (*entity.CDPResult, error) {
	ctx := crm.getCtx()
	redisKey := cdpRedisKeyPrefix + id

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

	// 反序列化为 CDPResult
	var singleResult entity.CDPResult
	if err := json.Unmarshal([]byte(valStr), &singleResult); err != nil {
		return nil, fmt.Errorf("反序列化CDP执行结果失败: id=%s, error=%v", id, err)
	}

	return &singleResult, nil
}
