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

// InstructionResultManager 是指令执行结果管理器，负责管理指令执行结果
// 支持HTTP服务器等待结果和WebSocket服务器添加结果的异步通信模式
// 使用通道机制实现结果的异步通知，支持超时等待
type InstructionResultManager struct {
	// results 是结果映射表，采用两级映射结构
	// 第一层key为node_id（节点ID），第二层key为tab_id（标签页ID），value为指令执行结果列表
	// 用于存储已完成的指令执行结果
	results map[string]map[int]*entity.InstructionResults
	// waiters 是等待通道映射表，key为node_id+tab_id的组合字符串，value为等待结果的通道
	// 当HTTP服务器等待结果时，会创建一个通道并注册到waiters中
	// 当WebSocket服务器添加结果时，会通过对应的通道通知等待者
	waiters map[string]chan *entity.InstructionResults
	// mu 是读写锁，用于保证并发访问时的线程安全
	// 读操作使用RLock，写操作使用Lock
	mu sync.RWMutex
}

// NewInstructionResultManager 创建并返回一个新的指令执行结果管理器实例
// 初始化空的结果映射表和等待通道映射表，返回的实例可以立即使用
func NewInstructionResultManager() *InstructionResultManager {
	return &InstructionResultManager{
		results: make(map[string]map[int]*entity.InstructionResults),
		waiters: make(map[string]chan *entity.InstructionResults),
	}
}

// AddResult 添加指令执行结果
// 如果该节点和标签页已有结果，则合并新结果到现有结果中；如果不存在，则添加新结果
// 同时检查是否有等待者，如果有则通过通道通知等待者
// nodeID: 节点ID，标识结果所属的节点
// tabID: 标签页ID，标识结果所属的标签页
// result: 包含指令执行结果的实体对象
func (irm *InstructionResultManager) AddResult(nodeID string, tabID int, result *entity.InstructionResults) {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	// 如果节点映射不存在，创建它
	if irm.results[nodeID] == nil {
		irm.results[nodeID] = make(map[int]*entity.InstructionResults)
	}

	// 如果已经有结果，则合并结果
	if existingResults, exists := irm.results[nodeID][tabID]; exists {
		existingResults.Results = append(existingResults.Results, result.Results...)
		g.Log().Infof(irm.getCtx(), "指令执行结果已合并: node_id=%s, tab_id=%d, result_count=%d", nodeID, tabID, len(existingResults.Results))
	} else {
		irm.results[nodeID][tabID] = result
		g.Log().Infof(irm.getCtx(), "指令执行结果已添加: node_id=%s, tab_id=%d, result_count=%d", nodeID, tabID, len(result.Results))
	}

	key := fmt.Sprintf("%s_%d", nodeID, tabID)

	// 如果有等待者，通知等待者
	if waiter, exists := irm.waiters[key]; exists {
		select {
		case waiter <- result:
			// 成功发送结果到等待通道
		default:
			// 通道已满，记录警告（这种情况理论上不应该发生，因为通道容量为1）
			g.Log().Warningf(irm.getCtx(), "等待通道已满，无法通知等待者: node_id=%s, tab_id=%d", nodeID, tabID)
		}
		// 清理等待通道，避免重复通知
		delete(irm.waiters, key)
	}
}

// WaitResult 等待指令执行结果（带超时机制）
// 首先检查是否已有结果，如果有则直接返回；如果没有，则创建等待通道并等待结果
// 如果在超时时间内收到结果则返回结果，如果超时则返回错误
// nodeID: 节点ID，标识要等待的结果所属的节点
// tabID: 标签页ID，标识要等待的结果所属的标签页
// timeout: 超时时间，如果在此时间内未收到结果，将返回超时错误
// 返回值: 第一个是指令执行结果（如果成功），第二个是错误信息（如果超时或失败）
func (irm *InstructionResultManager) WaitResult(nodeID string, tabID int, timeout time.Duration) (*entity.InstructionResults, error) {
	// 先检查是否已有结果，避免不必要的等待
	result, exists := irm.GetResult(nodeID, tabID)

	if exists {
		g.Log().Infof(irm.getCtx(), "指令执行结果已存在: node_id=%s, tab_id=%d, result_count=%d", nodeID, tabID, len(result.Results))
		irm.RemoveResult(nodeID, tabID)
		return result, nil
	}

	key := fmt.Sprintf("%s_%d", nodeID, tabID)

	// 创建等待通道
	irm.mu.Lock()
	waiter, exists := irm.waiters[key]
	if !exists {
		waiter = make(chan *entity.InstructionResults, 1)
		irm.waiters[key] = waiter
	}
	irm.mu.Unlock()

	// 设置超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 等待结果或超时
	select {
	case result := <-waiter:
		// 收到结果，删除结果映射表中的对应结果（结果已被等待者获取）
		irm.RemoveResult(nodeID, tabID)
		g.Log().Infof(irm.getCtx(), "收到指令执行结果并已删除: node_id=%s, tab_id=%d, result_count=%d", nodeID, tabID, len(result.Results))
		return result, nil
	case <-ctx.Done():
		// 超时，清理等待通道并返回错误
		irm.mu.Lock()
		delete(irm.waiters, key)
		irm.mu.Unlock()
		g.Log().Warningf(irm.getCtx(), "等待指令执行结果超时: node_id=%s, tab_id=%d, timeout=%v", nodeID, tabID, timeout)
		return nil, fmt.Errorf("等待指令执行结果超时: node_id=%s, tab_id=%d", nodeID, tabID)
	}
}

// GetResult 获取指令执行结果（不等待，立即返回）
// 如果结果存在则返回结果和true，如果不存在则返回nil和false
// nodeID: 节点ID，标识要查询的结果所属的节点
// tabID: 标签页ID，标识要查询的结果所属的标签页
// 返回值: 第一个是指令执行结果（如果存在），第二个是是否存在标志（true表示存在，false表示不存在）
func (irm *InstructionResultManager) GetResult(nodeID string, tabID int) (*entity.InstructionResults, bool) {
	irm.mu.RLock()
	defer irm.mu.RUnlock()

	// 检查结果是否存在
	if nodeResults, nodeExists := irm.results[nodeID]; nodeExists {
		if result, exists := nodeResults[tabID]; exists {
			return result, true
		}
	}

	return nil, false
}

// RemoveResult 移除指定节点和标签页的指令执行结果
// 如果删除后节点下没有结果了，则同时删除节点映射
// nodeID: 节点ID，标识要移除的结果所属的节点
// tabID: 标签页ID，标识要移除的结果所属的标签页
func (irm *InstructionResultManager) RemoveResult(nodeID string, tabID int) {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	delete(irm.results[nodeID], tabID)

	// 如果节点下没有结果了，删除节点映射，避免内存泄漏
	if len(irm.results[nodeID]) == 0 {
		delete(irm.results, nodeID)
	}

	g.Log().Infof(irm.getCtx(), "指令执行结果已移除: node_id=%s, tab_id=%d", nodeID, tabID)
}

// CleanExpiredResults 清理过期的指令执行结果
// 由于InstructionResult结构中没有时间戳字段，此方法目前未实现具体逻辑
// 如果需要实现过期清理功能，需要在InstructionResult中添加CreatedAt或CompletedAt字段
// maxAge: 最大保留时间，超过此时间的结果将被清理
func (irm *InstructionResultManager) CleanExpiredResults(maxAge time.Duration) {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	now := time.Now()
	expiredCount := 0

	// 这里需要结果中包含时间戳才能判断是否过期
	// 由于InstructionResult没有时间戳字段，暂时不实现过期清理
	// 如果需要，可以在InstructionResult中添加CreatedAt或CompletedAt字段
	_ = now
	_ = maxAge
	_ = expiredCount

	g.Log().Infof(irm.getCtx(), "清理过期指令执行结果完成，已清理数量: %d", expiredCount)
}

// Cleanup 清理所有结果和等待通道
// 关闭所有等待通道，清空结果映射表，用于程序退出或重置时调用
func (irm *InstructionResultManager) Cleanup() {
	irm.mu.Lock()
	defer irm.mu.Unlock()

	// 关闭所有等待通道，通知所有等待者（如果有）
	for key, waiter := range irm.waiters {
		close(waiter)
		delete(irm.waiters, key)
	}

	// 清空结果映射表
	irm.results = make(map[string]map[int]*entity.InstructionResults)
	g.Log().Infof(irm.getCtx(), "指令执行结果管理器已清理")
}

// getCtx 获取上下文对象，用于日志记录
// 返回一个后台上下文，供日志记录函数使用
func (irm *InstructionResultManager) getCtx() context.Context {
	return context.Background()
}
