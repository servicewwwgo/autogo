// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 所有管理器都使用读写锁保证并发安全，支持多协程并发访问
package manager

import (
	"context"
	"fmt"
	"sync"
	"time"

	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// CDPResultManager 是CDP执行结果管理器，负责管理Chrome DevTools Protocol命令执行结果
// 支持HTTP服务器等待结果和WebSocket服务器添加结果的异步通信模式
// 使用通道机制实现结果的异步通知，支持超时等待
type CDPResultManager struct {
	// results 是结果映射表，采用两级映射结构
	// 第一层key为node_id（节点ID），第二层key为id（命令ID），value为CDP命令执行结果
	// 用于存储已完成的CDP命令执行结果
	results map[string]map[string]*entity.CDPResult
	// waiters 是等待通道映射表，key为node_id+id的组合字符串，value为等待结果的通道
	// 当HTTP服务器等待结果时，会创建一个通道并注册到waiters中
	// 当WebSocket服务器添加结果时，会通过对应的通道通知等待者
	waiters map[string]chan *entity.CDPResult
	// mu 是读写锁，用于保证并发访问时的线程安全
	// 读操作使用RLock，写操作使用Lock
	mu sync.RWMutex
}

// NewCDPResultManager 创建并返回一个新的CDP执行结果管理器实例
// 初始化空的结果映射表和等待通道映射表，返回的实例可以立即使用
func NewCDPResultManager() *CDPResultManager {
	return &CDPResultManager{
		results: make(map[string]map[string]*entity.CDPResult),
		waiters: make(map[string]chan *entity.CDPResult),
	}
}

// AddResult 添加CDP命令执行结果
// 存储结果到映射表中，同时检查是否有等待者，如果有则通过通道通知等待者
// nodeID: 节点ID，标识结果所属的节点
// id: 命令ID，标识结果所属的CDP命令
// result: 包含CDP命令执行结果的实体对象
func (crm *CDPResultManager) AddResult(nodeID string, id string, result *entity.CDPResult) {
	crm.mu.Lock()
	defer crm.mu.Unlock()

	// 如果节点映射不存在，创建它
	if _, exists := crm.results[nodeID]; !exists {
		crm.results[nodeID] = make(map[string]*entity.CDPResult)
	}
	// 存储结果
	crm.results[nodeID][id] = result
	g.Log().Infof(crm.getCtx(), "CDP执行结果已添加: node_id=%s, id=%s, success=%v", nodeID, id, result.Success)

	// 如果有等待者，通知等待者
	if waiter, exists := crm.waiters[nodeID+id]; exists {
		select {
		case waiter <- result:
			// 成功发送结果到等待通道
		default:
			// 通道已满，记录警告（这种情况理论上不应该发生，因为通道容量为1）
			g.Log().Warningf(crm.getCtx(), "等待通道已满，无法通知等待者: node_id=%s, id=%s", nodeID, id)
		}
		// 清理等待通道，避免重复通知
		delete(crm.waiters, nodeID+id)
	}
}

// WaitResult 等待CDP命令执行结果（带超时机制）
// 首先检查是否已有结果，如果有则直接返回；如果没有，则创建等待通道并等待结果
// 如果在超时时间内收到结果则返回结果，如果超时则返回错误
// nodeID: 节点ID，标识要等待的结果所属的节点
// id: 命令ID，标识要等待的结果所属的CDP命令
// timeout: 超时时间，如果在此时间内未收到结果，将返回超时错误
// 返回值: 第一个是CDP执行结果（如果成功），第二个是错误信息（如果超时或失败）
func (crm *CDPResultManager) WaitResult(nodeID string, id string, timeout time.Duration) (*entity.CDPResult, error) {

	// 先检查是否已有结果，避免不必要的等待
	result, exists := crm.GetResult(nodeID, id)

	if exists {
		g.Log().Infof(crm.getCtx(), "CDP执行结果已存在: node_id=%s, id=%s", nodeID, id)
		crm.RemoveResult(nodeID, id)
		return result, nil
	}

	// 创建等待通道
	crm.mu.Lock()
	waiter, exists := crm.waiters[nodeID+id]
	if !exists {
		waiter = make(chan *entity.CDPResult, 1)
		crm.waiters[nodeID+id] = waiter
	}
	crm.mu.Unlock()

	// 设置超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 等待结果或超时
	select {
	case result := <-waiter:
		// 收到结果，删除结果映射表中的对应结果（结果已被等待者获取）
		g.Log().Infof(crm.getCtx(), "收到CDP执行结果: node_id=%s, id=%s, success=%v", nodeID, id, result.Success)
		crm.RemoveResult(nodeID, id)
		return result, nil
	case <-ctx.Done():
		// 超时，清理等待通道并返回错误
		crm.mu.Lock()
		delete(crm.waiters, nodeID+id)
		crm.mu.Unlock()
		g.Log().Warningf(crm.getCtx(), "等待CDP执行结果超时: node_id=%s, id=%s, timeout=%v", nodeID, id, timeout)
		return nil, fmt.Errorf("等待CDP执行结果超时: node_id=%s, id=%s", nodeID, id)
	}
}

// GetResult 获取CDP命令执行结果（不等待，立即返回）
// 如果结果存在则返回结果和true，如果不存在则返回nil和false
// nodeID: 节点ID，标识要查询的结果所属的节点
// id: 命令ID，标识要查询的结果所属的CDP命令
// 返回值: 第一个是CDP执行结果（如果存在），第二个是是否存在标志（true表示存在，false表示不存在）
func (crm *CDPResultManager) GetResult(nodeID string, id string) (*entity.CDPResult, bool) {
	crm.mu.RLock()
	defer crm.mu.RUnlock()

	// 检查结果是否存在
	if nodeResults, nodeExists := crm.results[nodeID]; nodeExists {
		// 检查命令ID是否存在
		if result, exists := nodeResults[id]; exists {
			return result, true
		}
	}

	return nil, false
}

// RemoveResult 移除指定节点和命令ID的CDP执行结果
// 如果删除后节点下没有结果了，则同时删除节点映射
// nodeID: 节点ID，标识要移除的结果所属的节点
// id: 命令ID，标识要移除的结果所属的CDP命令
func (crm *CDPResultManager) RemoveResult(nodeID string, id string) {
	crm.mu.Lock()
	defer crm.mu.Unlock()

	delete(crm.results[nodeID], id)

	// 如果节点下没有结果了，删除节点映射，避免内存泄漏
	if len(crm.results[nodeID]) == 0 {
		delete(crm.results, nodeID)
	}

	g.Log().Infof(crm.getCtx(), "CDP执行结果已移除: node_id=%s, id=%s", nodeID, id)
}

// CleanExpiredResults 清理过期的CDP执行结果
// 由于CDPResult结构中没有时间戳字段，此方法目前未实现具体逻辑
// 如果需要实现过期清理功能，需要在CDPResult中添加CreatedAt或CompletedAt字段
// maxAge: 最大保留时间，超过此时间的结果将被清理
func (crm *CDPResultManager) CleanExpiredResults(maxAge time.Duration) {
	crm.mu.Lock()
	defer crm.mu.Unlock()

	now := time.Now()
	expiredCount := 0

	// 这里需要结果中包含时间戳才能判断是否过期
	// 由于CDPResult没有时间戳字段，暂时不实现过期清理
	// 如果需要，可以在CDPResult中添加CreatedAt或CompletedAt字段
	_ = now
	_ = maxAge
	_ = expiredCount

	g.Log().Infof(crm.getCtx(), "清理过期CDP执行结果完成，已清理数量: %d", expiredCount)
}

// Cleanup 清理所有结果和等待通道
// 关闭所有等待通道，清空结果映射表，用于程序退出或重置时调用
func (crm *CDPResultManager) Cleanup() {
	crm.mu.Lock()
	defer crm.mu.Unlock()

	// 关闭所有等待通道，通知所有等待者（如果有）
	for key, waiter := range crm.waiters {
		close(waiter)
		delete(crm.waiters, key)
	}

	// 清空结果映射表
	crm.results = make(map[string]map[string]*entity.CDPResult)
	g.Log().Infof(crm.getCtx(), "CDP执行结果管理器已清理")
}

// getCtx 获取上下文对象，用于日志记录
// 返回一个后台上下文，供日志记录函数使用
func (crm *CDPResultManager) getCtx() context.Context {
	return context.Background()
}
