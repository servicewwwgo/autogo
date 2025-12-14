// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 所有管理器都使用读写锁保证并发安全，支持多协程并发访问
package manager

import (
	"context"
	"sync"

	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// NodeManager 是节点管理器，负责管理所有浏览器节点的状态信息
// 提供节点的添加、删除、查询等功能，使用读写锁保证并发安全
// 节点管理器维护一个节点映射表，以节点ID为键存储节点信息
type NodeManager struct {
	// nodes 是节点映射表，key为node_id（节点ID），value为节点实体对象
	// 用于快速查找和访问节点信息
	nodes map[string]*entity.Node
	// mu 是读写锁，用于保证并发访问时的线程安全
	// 读操作使用RLock，写操作使用Lock
	mu sync.RWMutex
}

// NewNodeManager 创建并返回一个新的节点管理器实例
// 初始化空的节点映射表，返回的实例可以立即使用
func NewNodeManager() *NodeManager {
	return &NodeManager{
		nodes: make(map[string]*entity.Node),
	}
}

// AddNode 添加或更新节点信息
// 如果节点ID已存在，则更新节点信息；如果不存在，则添加新节点
// nodeID: 节点的唯一标识符
// node: 包含节点信息的实体对象（节点类型、ID、名称、令牌等）
func (nm *NodeManager) AddNode(nodeID string, node *entity.Node) {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	nm.nodes[nodeID] = node
	g.Log().Infof(nm.getCtx(), "节点已添加/更新: node_id=%s, node_name=%s", nodeID, node.NodeName)
}

// RemoveNode 移除指定ID的节点
// 如果节点存在则删除，如果不存在则不做任何操作
// nodeID: 要移除的节点的唯一标识符
func (nm *NodeManager) RemoveNode(nodeID string) {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if node, exists := nm.nodes[nodeID]; exists {
		delete(nm.nodes, nodeID)
		g.Log().Infof(nm.getCtx(), "节点已移除: node_id=%s, node_name=%s", nodeID, node.NodeName)
	} else {
		g.Log().Infof(nm.getCtx(), "移除节点失败，节点不存在: node_id=%s", nodeID)
	}
}

// GetNode 根据节点ID获取节点信息
// 返回节点实体对象和是否存在标志
// nodeID: 要查询的节点的唯一标识符
// 返回值: 第一个是节点实体对象（如果存在），第二个是是否存在标志（true表示存在，false表示不存在）
func (nm *NodeManager) GetNode(nodeID string) (*entity.Node, bool) {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	node, exists := nm.nodes[nodeID]
	if exists {
		g.Log().Infof(nm.getCtx(), "获取节点信息成功: node_id=%s, node_name=%s", nodeID, node.NodeName)
	} else {
		g.Log().Infof(nm.getCtx(), "节点不存在: node_id=%s", nodeID)
	}
	return node, exists
}

// GetAllNodes 获取所有节点的列表
// 返回当前管理器中所有节点的切片，如果没有任何节点则返回空切片
// 返回值: 包含所有节点实体的切片
func (nm *NodeManager) GetAllNodes() []*entity.Node {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	nodes := make([]*entity.Node, 0, len(nm.nodes))
	for _, node := range nm.nodes {
		nodes = append(nodes, node)
	}
	g.Log().Infof(nm.getCtx(), "获取所有节点列表成功，节点数量: %d", len(nodes))
	return nodes
}

// IsNodeOnline 检查指定ID的节点是否在线
// 通过检查节点是否存在于映射表中来判断节点是否在线
// nodeID: 要检查的节点的唯一标识符
// 返回值: true表示节点在线，false表示节点不在线
func (nm *NodeManager) IsNodeOnline(nodeID string) bool {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	_, exists := nm.nodes[nodeID]
	if exists {
		g.Log().Infof(nm.getCtx(), "节点在线检查: node_id=%s, status=online", nodeID)
	} else {
		g.Log().Infof(nm.getCtx(), "节点在线检查: node_id=%s, status=offline", nodeID)
	}
	return exists
}

// getCtx 获取上下文对象，用于日志记录
// 返回一个后台上下文，供日志记录函数使用
func (nm *NodeManager) getCtx() context.Context {
	return context.Background()
}
