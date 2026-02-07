// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和HTTP结果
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
//   - internal/logic/http/http.go - HTTP请求执行逻辑，通过管理器等待结果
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

// HttpResultManager 是HTTP执行结果管理器，负责管理HTTP请求执行结果
//
// 业务逻辑：实现HTTP服务器和WebSocket服务器之间的异步通信，当HTTP服务器发送HTTP请求后，
// 需要等待WebSocket服务器返回执行结果，通过通道机制实现异步通知，避免HTTP请求长时间阻塞。
//
// 实现方式：使用内存缓存（gcache）存储结果数据，使用通道（channel）实现等待者通知机制，
// 使用读写锁保护并发访问，通过TTL（默认15分钟）自动管理数据过期。
//
// 注意事项：
//   - 每个id只保存一个结果，新结果会覆盖旧结果
//   - 结果是一次性消费的，获取后会被删除，多个等待者只有第一个能获取到结果
//   - waiters映射表保留在内存中，因为通道无法序列化
//   - 通道容量为1，理论上不会出现通道已满的情况，但代码中已做防护处理
//
// 相关代码：
//   - internal/service/manager.go - GetHttpResultManager() 获取管理器实例
//   - internal/websocket/server.go - WebSocket服务器通过 AddResult() 添加结果
//   - internal/logic/http/http.go - HTTP请求执行逻辑，通过 WaitResult() 等待结果
type HttpResultManager struct {
	// results 存储请求ID到结果及过期时间的映射
	results *gcache.Cache
	// waiters 是等待通道映射表
	// key: id（请求ID）
	// value: 等待HTTP请求结果的通道，当 HTTP 服务器等待结果时创建，WebSocket 服务器添加结果时通过通道通知等待者
	waiters map[string]chan *entity.HttpResult

	// defaultTTL 是默认的结果保存时间
	defaultTTL time.Duration

	// mu 是读写锁，用于保护内存中的映射表的并发访问
	mu gmutex.RWMutex
}

// NewHttpResultManager 创建并返回一个新的HTTP执行结果管理器实例
//
// 业务逻辑：初始化HTTP结果管理器，为HTTP服务器和WebSocket服务器之间的异步通信做准备，
// 确保管理器在应用启动时即可使用，支持HTTP请求执行结果的存储和查询。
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
//   - *HttpResultManager: 新的HTTP执行结果管理器实例
func NewHttpResultManager() *HttpResultManager {
	return &HttpResultManager{
		results:    gcache.New(),
		waiters:    make(map[string]chan *entity.HttpResult),
		defaultTTL: 15 * time.Minute,
	}
}

// AddResult 添加HTTP请求执行结果
//
// 业务逻辑：当WebSocket服务器收到HTTP请求的执行结果时，调用此方法将结果存储到管理器，
// 并通知正在等待结果的HTTP请求，实现异步结果传递，避免HTTP请求长时间阻塞。
//
// 实现方式：使用写锁保护并发访问，将结果存储到内存缓存（gcache）中，设置TTL为15分钟。
// 如果存在等待通道，通过select语句非阻塞地发送结果到通道，通知等待者；发送成功后删除等待通道。
//
// 注意事项：
//   - 每个id只保存一个结果，新结果会覆盖旧结果
//   - 如果通道已满（理论上不应该发生，因为通道容量为1），结果仍会保存到缓存中，等待者可通过GetResult获取
//   - 通道发送失败时不会删除等待通道，让等待者超时后自己清理
//   - 使用写锁确保并发安全，但会阻塞其他写操作
//
// 相关代码：
//   - internal/websocket/server.go - WebSocket服务器处理HTTP执行结果时调用此方法
//   - WaitResult() - HTTP服务器等待结果时创建等待通道
//
// Args:
//   - id: 请求ID，标识结果所属的HTTP请求
//   - result: 包含HTTP请求执行结果的实体对象
func (hrm *HttpResultManager) AddResult(ctx context.Context, id string, result *entity.HttpResult) error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	hrm.results.Set(ctx, id, result, hrm.defaultTTL)

	g.Log().Infof(ctx, "HTTP执行结果已添加: id=%s", id)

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
// 业务逻辑：当HTTP服务器发送HTTP请求后，需要等待WebSocket服务器返回执行结果，
// 通过此方法实现异步等待机制，避免HTTP请求长时间阻塞，提升系统并发处理能力。
//
// 实现方式：首先检查缓存中是否已有结果，如果有则直接返回并删除；如果没有，创建等待通道并注册到waiters映射表，
// 使用context.WithTimeout设置超时上下文，通过select语句等待通道接收结果或超时，超时后清理等待通道。
//
// 注意事项：
//   - 结果是一次性消费的，获取后会被删除，确保每个结果只被使用一次
//   - 如果有多个等待者，只有第一个能获取到结果，其他等待者会超时
//   - 如果通道已存在（之前的等待者可能已超时），直接使用现有通道，避免竞争
//   - 超时后会清理等待通道，避免内存泄漏
//   - 通道关闭时会收到nil，需要检查并返回错误
//
// 相关代码：
//   - internal/logic/http/http.go - HTTP请求执行逻辑调用此方法等待结果
//   - AddResult() - WebSocket服务器通过此方法添加结果并通知等待者
//
// Args:
//   - id: 请求ID，标识要等待的结果所属的HTTP请求
//   - timeout: 超时时间，如果在此时间内未收到结果，将返回超时错误
//
// Returns:
//   - *entity.HttpResult: HTTP执行结果（如果成功）
//   - error: 错误信息（如果超时或失败）
func (hrm *HttpResultManager) WaitResult(ctx context.Context, id string, timeout time.Duration) (*entity.HttpResult, error) {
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
		waiter = make(chan *entity.HttpResult, 1)
		hrm.waiters[id] = waiter
	}
	// 如果通道已存在，说明之前的等待者可能已经超时，但通道还在
	// 我们直接使用现有通道，这样可以避免多个等待者竞争
	// 注意：如果有多个等待者，只有第一个能收到结果，这是预期的行为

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
		return nil, fmt.Errorf("等待HTTP执行结果超时: %w", timeoutCtx.Err())
	}
}

// GetResult 获取HTTP请求执行结果（不等待，立即返回）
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
//   - id: 请求ID，标识要查询的结果所属的HTTP请求
//
// Returns:
//   - *entity.HttpResult: HTTP执行结果（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (hrm *HttpResultManager) GetResult(ctx context.Context, id string) (*entity.HttpResult, bool) {
	hrm.mu.RLock()
	defer hrm.mu.RUnlock()

	entry, err := hrm.results.Get(ctx, id)

	if err != nil || entry == nil {
		return nil, false
	}

	result, ok := entry.Val().(*entity.HttpResult)

	if !ok {
		return nil, false
	}

	g.Log().Infof(ctx, "从内存获取 HTTP 执行结果成功: id=%s", id)
	return result, true
}

// RemoveResult 移除指定请求ID的HTTP执行结果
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
//
// 相关代码：
//   - WaitResult() - 获取结果后调用此方法删除结果，确保一次性消费
//
// Args:
//   - id: 请求ID，标识要移除的结果所属的HTTP请求
func (hrm *HttpResultManager) RemoveResult(ctx context.Context, id string) error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	_, err := hrm.results.Remove(ctx, id)

	if waiter, exists := hrm.waiters[id]; exists {
		close(waiter)
		delete(hrm.waiters, id)
	}

	if err != nil {
		return err
	}

	g.Log().Infof(ctx, "HTTP执行结果已移除: id=%s", id)
	return nil
}

// Cleanup 清理所有等待通道和结果数据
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
func (hrm *HttpResultManager) Cleanup(ctx context.Context) {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	// 关闭所有等待通道，通知所有等待者（如果有）
	for key, waiter := range hrm.waiters {
		close(waiter)
		delete(hrm.waiters, key)
	}

	// 清空结果
	hrm.results.Clear(ctx)

	g.Log().Infof(ctx, "HTTP执行结果管理器已清理")
}
