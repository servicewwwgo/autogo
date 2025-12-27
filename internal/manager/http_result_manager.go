// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和HTTP结果
// 管理器使用读写锁保护内存中的数据结构
package manager

import (
	"context"
	"fmt"
	"sync"
	"time"

	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type httpResultEntry struct {
	result   *entity.HTTPResult
	expireAt time.Time
}

// HTTPResultManager 是HTTP请求执行结果管理器，负责管理HTTP请求执行结果
//
// 功能特性:
//   - 支持 HTTP 服务器等待结果和 WebSocket 服务器添加结果的异步通信模式
//   - 使用通道机制实现结果的异步通知，支持超时等待
//   - 结果数据存储在内存中，使用 TTL 管理过期
//   - 每个 id 只保存一个结果，新结果会覆盖旧结果
//
// 注意: waiters 保留在内存中，因为通道无法序列化
type HTTPResultManager struct {
	// results 存储命令ID到结果及过期时间的映射
	results map[string]*httpResultEntry
	// waiters 是等待通道映射表
	// key: id（命令ID）
	// value: 等待HTTP请求结果的通道，当 HTTP 服务器等待结果时创建，WebSocket 服务器添加结果时通过通道通知等待者
	waiters map[string]chan *entity.HTTPResult

	// defaultTTL 是默认的结果保存时间
	// 当结果保存到内存时，会使用此默认 TTL 设置过期时间
	defaultTTL time.Duration

	// mu 是读写锁，用于保护内存中的映射表的并发访问
	mu sync.RWMutex
}

// NewHTTPResultManager 创建并返回一个新的HTTP请求执行结果管理器实例
//
// 初始化空的等待通道映射表与结果映射表，返回的实例可以立即使用。
// 默认 TTL 为 30 分钟，结果数据存储在内存中，使用 TTL 自动管理过期。
//
// Returns:
//   - *HTTPResultManager: 新的HTTP请求执行结果管理器实例
func NewHTTPResultManager() *HTTPResultManager {
	return &HTTPResultManager{
		results:    make(map[string]*httpResultEntry),
		waiters:    make(map[string]chan *entity.HTTPResult),
		defaultTTL: 30 * time.Minute,
	}
}

// AddResult 添加HTTP请求执行结果
//
// 将结果存储到内存中，每个 id 只保存一个结果（新结果会覆盖旧结果）。
// 如果有等待者，则通过通道通知等待者。
//
// Args:
//   - ctx: 上下文对象
//   - id: 命令ID，标识结果所属的HTTP请求
//   - result: 包含HTTP请求执行结果的实体对象
//
// Returns:
//   - error: 如果操作失败则返回错误，成功则返回nil
func (hrm *HTTPResultManager) AddResult(ctx context.Context, id string, result *entity.HTTPResult) error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	hrm.results[id] = &httpResultEntry{
		result:   result,
		expireAt: time.Now().Add(hrm.defaultTTL),
	}

	g.Log().Infof(ctx, "HTTP执行结果已添加: id=%s, success=%v", id, result.Success)

	// 如果有等待者，通知等待者
	if waiter, exists := hrm.waiters[id]; exists {
		select {
		case waiter <- result:
			// 成功发送结果到等待通道，通知后删除等待通道
			delete(hrm.waiters, id)
		default:
			// 通道已满，记录警告（这种情况理论上不应该发生，因为通道容量为1）
			// 但数据已保存在内存中，等待者可以通过 GetResult 获取，所以不返回错误
			g.Log().Warningf(ctx, "等待通道已满，无法通知等待者: id=%s，等待者可通过 GetResult 获取结果", id)
			// 不删除等待通道，让等待者超时后自己清理
		}
	}

	return nil
}

// WaitResult 等待HTTP请求执行结果（带超时机制）
//
// 首先检查是否已有结果，如果有则直接返回结果；如果没有，则创建等待通道并等待结果。
// 如果在超时时间内收到结果则返回结果，如果超时则返回错误。
// 注意：结果是一次性消费的，获取后会被删除。如果有多个等待者，只有第一个能获取到结果。
//
// Args:
//   - ctx: 上下文对象
//   - id: 命令ID，标识要等待的结果所属的HTTP请求
//   - timeout: 超时时间，如果在此时间内未收到结果，将返回超时错误
//
// Returns:
//   - *entity.HTTPResult: HTTP执行结果（如果成功）
//   - error: 错误信息（如果超时或失败）
func (hrm *HTTPResultManager) WaitResult(ctx context.Context, id string, timeout time.Duration) (*entity.HTTPResult, error) {
	// 先检查是否已有结果，避免不必要的等待
	if result, exists := hrm.GetResult(ctx, id); exists {
		// 删除结果，确保一次性消费
		// 注意：如果有多个等待者，只有第一个能获取到结果
		hrm.RemoveResult(ctx, id)
		g.Log().Infof(ctx, "HTTP执行结果已存在: id=%s", id)
		return result, nil
	}

	// 创建等待通道
	hrm.mu.Lock()
	waiter, exists := hrm.waiters[id]
	if !exists {
		// 创建新的等待通道
		waiter = make(chan *entity.HTTPResult, 1)
		hrm.waiters[id] = waiter
	} else {
		// 如果通道已存在，可能是之前的等待者超时了但通道还在
		// 为了安全起见，检查通道是否有数据，如果有则重新创建
		select {
		case result := <-waiter:
			// 通道中有数据，说明之前的等待者已经超时，但结果刚到达
			// 重新创建通道，并将结果放回去（让当前等待者获取）
			waiter = make(chan *entity.HTTPResult, 1)
			hrm.waiters[id] = waiter
			// 将结果放回通道，让当前等待者获取
			waiter <- result
		default:
			// 通道正常且为空，可以继续使用
		}
	}
	hrm.mu.Unlock()

	// 设置超时上下文
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 等待结果或超时
	select {
	case result := <-waiter:
		// 检查结果是否为 nil（通道关闭时会收到 nil）
		if result == nil {
			// 通道被关闭，清理等待通道并返回错误
			hrm.mu.Lock()
			delete(hrm.waiters, id)
			hrm.mu.Unlock()
			g.Log().Warningf(ctx, "等待通道已关闭: id=%s", id)
			return nil, fmt.Errorf("等待通道已关闭: id=%s", id)
		}
		g.Log().Infof(ctx, "收到HTTP执行结果: id=%s, success=%v", id, result.Success)
		return result, nil
	case <-timeoutCtx.Done():
		// 超时，清理等待通道并返回错误
		hrm.mu.Lock()
		delete(hrm.waiters, id)
		hrm.mu.Unlock()

		g.Log().Warningf(ctx, "等待HTTP执行结果超时: id=%s, timeout=%v", id, timeout)
		return nil, fmt.Errorf("等待HTTP执行结果超时: id=%s, timeout=%v", id, timeout)
	}
}

// GetResult 获取HTTP请求执行结果（不等待，立即返回）
//
// 如果结果存在且未过期则返回结果和 true，如果不存在或过期则返回 nil 和 false。
//
// Args:
//   - ctx: 上下文对象
//   - id: 命令ID，标识要查询的结果所属的HTTP请求
//
// Returns:
//   - *entity.HTTPResult: HTTP执行结果（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (hrm *HTTPResultManager) GetResult(ctx context.Context, id string) (*entity.HTTPResult, bool) {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	entry, exists := hrm.results[id]

	if !exists || entry == nil {
		return nil, false
	}

	if hrm.isExpired(ctx, entry) {
		hrm.removeResultUnsafeLocked(ctx, id)
		return nil, false
	}

	g.Log().Infof(ctx, "从内存获取 HTTP 执行结果成功: id=%s", id)
	return entry.result, true
}

// RemoveResult 移除指定命令ID的HTTP执行结果
//
// 从内存中删除对应的结果。
//
// Args:
//   - ctx: 上下文对象
//   - id: 命令ID，标识要移除的结果所属的HTTP请求
//
// Returns:
//   - error: 如果操作失败则返回错误，成功则返回nil
func (hrm *HTTPResultManager) RemoveResult(ctx context.Context, id string) error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	hrm.removeResultUnsafeLocked(ctx, id)

	g.Log().Infof(ctx, "HTTP执行结果已移除: id=%s", id)
	return nil
}

// Cleanup 清理所有等待通道
//
// 关闭所有等待通道，用于程序退出或重置时调用。
// 注意：结果由 TTL 控制，这里清理内存中的等待通道与结果。
//
// Args:
//   - ctx: 上下文对象
func (hrm *HTTPResultManager) Cleanup(ctx context.Context) {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	// 关闭所有等待通道，通知所有等待者（如果有）
	for key, waiter := range hrm.waiters {
		close(waiter)
		delete(hrm.waiters, key)
	}

	// 清空结果
	hrm.results = make(map[string]*httpResultEntry)

	g.Log().Infof(ctx, "HTTP执行结果管理器已清理")
}

// removeResultUnsafeLocked 删除结果及等待通道（调用方需持有写锁）
func (hrm *HTTPResultManager) removeResultUnsafeLocked(ctx context.Context, id string) {
	delete(hrm.results, id)
	if waiter, exists := hrm.waiters[id]; exists {
		close(waiter)
		delete(hrm.waiters, id)
	}
	g.Log().Infof(ctx, "HTTP执行结果已移除: id=%s", id)
}

// isExpired 判断结果是否已过期
func (hrm *HTTPResultManager) isExpired(ctx context.Context, entry *httpResultEntry) bool {
	if entry == nil || entry.result == nil {
		g.Log().Infof(ctx, "HTTP执行结果为空或记录缺失，视为已过期")
		return true
	}

	g.Log().Infof(ctx, "判断HTTP执行结果是否已过期: id=%s, expire_at=%v", entry.result.ID, entry.expireAt)
	return time.Now().After(entry.expireAt)
}
