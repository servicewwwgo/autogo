// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 管理器使用读写锁保护内存中的数据结构
package manager

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	// nodeDefaultTTL 是节点的默认过期时间（10分钟）
	nodeDefaultTTL = 10 * time.Minute
)

type nodeEntry struct {
	node     *entity.Node
	expireAt time.Time
}

// NodeManager 是节点管理器，负责管理所有浏览器节点的状态信息
//
// 功能特性:
//   - 节点数据存储在内存中，使用过期时间控制节点有效性
//   - 每个节点只保存一个 Node 对象，新节点会覆盖旧节点
//   - 使用内存中的 map 维护节点名称到节点ID的映射，提高查询效率
//   - 默认 TTL 为 10 分钟，超过未更新将视为过期并清理
//
// 注意: 内存映射需要使用读写锁保护
type NodeManager struct {
	// nodes 存储节点ID到节点信息及过期时间的映射
	nodes map[string]*nodeEntry
	// nameToID 是节点名称到节点ID的映射
	// key: 节点名称，value: 节点ID
	nameToID map[string]string
	// rwmu 是读写锁，用于保护 nameToID 的并发访问
	rwmu sync.RWMutex
}

// NewNodeManager 创建并返回一个新的节点管理器实例
//
// 返回的实例可以立即使用，节点数据存储在内存中并由 TTL 控制有效期。
func NewNodeManager(ctx context.Context) *NodeManager {
	nm := &NodeManager{
		nodes:    make(map[string]*nodeEntry),
		nameToID: make(map[string]string),
	}

	// 内存模式无需从外部存储恢复，保持空映射即可
	g.Log().Info(ctx, "节点管理器已初始化（内存存储模式）")
	return nm
}

// AddNode 添加或更新节点信息
//
// 将节点存储到内存中，每个 nodeID 只保存一个节点（新节点会覆盖旧节点）。
// 设置 10 分钟的过期时间，并同步更新内存中的节点名称到节点ID的映射。
//
// Args:
//   - nodeID: 节点的唯一标识符
//   - node: 包含节点信息的实体对象（节点类型、ID、名称、令牌等）
//
// Returns:
//   - error: 如果操作失败则返回错误，成功则返回nil
func (nm *NodeManager) AddNode(ctx context.Context, nodeID string, node *entity.Node) error {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	var oldNodeName string

	if entry, exists := nm.nodes[nodeID]; exists && entry != nil && !nm.isExpired(entry) {
		oldNodeName = entry.node.NodeName
	}

	nm.nodes[nodeID] = &nodeEntry{
		node:     node,
		expireAt: time.Now().Add(nodeDefaultTTL),
	}

	// 更新内存映射
	nm.updateNameToIDMappingLocked(oldNodeName, node)

	g.Log().Infof(ctx, "节点已添加/更新: node_id=%s, node_name=%s", nodeID, node.NodeName)
	return nil
}

// RemoveNode 移除指定ID的节点
//
// 从内存中移除指定节点及其名称映射。
//
// Args:
//   - nodeID: 要移除的节点的唯一标识符
func (nm *NodeManager) RemoveNode(ctx context.Context, nodeID string) error {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	delete(nm.nodes, nodeID)
	nm.removeNodeIDFromMappingByIDLocked(nodeID)

	g.Log().Infof(ctx, "节点已移除: node_id=%s", nodeID)
	return nil
}

// GetNode 根据节点ID获取节点信息
//
// 从内存中读取指定 nodeID 的节点信息。
//
// Args:
//   - nodeID: 要查询的节点的唯一标识符
//
// Returns:
//   - *entity.Node: 节点实体对象（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (nm *NodeManager) GetNode(ctx context.Context, nodeID string) (*entity.Node, bool) {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	entry, exists := nm.nodes[nodeID]

	if !exists || entry == nil {
		return nil, false
	}

	if nm.isExpired(entry) {
		nm.removeNodeUnsafeLocked(nodeID)
		return nil, false
	}

	g.Log().Infof(ctx, "从内存获取节点信息成功: node_id=%s", nodeID)
	return entry.node, true
}

// GetNodeByName 根据节点名称获取节点信息
//
// 使用内存映射快速查找节点ID，然后从内存获取节点信息。
// 返回第一个匹配的节点（如果有多个节点使用相同名称）。
//
// Args:
//   - nodeName: 要查询的节点名称
//
// Returns:
//   - *entity.Node: 节点实体对象（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (nm *NodeManager) GetNodeByName(ctx context.Context, nodeName string) (*entity.Node, bool) {
	// 从内存映射中获取节点ID列表
	nm.rwmu.RLock()
	nodeID, exists := nm.nameToID[nodeName]
	nm.rwmu.RUnlock()

	// 如果节点ID不存在，则返回false
	if !exists || nodeID == "" {
		return nil, false
	}

	g.Log().Infof(ctx, "从内存获取节点信息: node_name=%s", nodeName)
	// 从内存获取节点信息
	return nm.GetNode(ctx, nodeID)
}

// getAllNodeIDs 从内存获取所有有效的节点ID（内部方法）
//
// Returns:
//   - []string: 节点ID列表
func (nm *NodeManager) getAllNodeIDs(ctx context.Context) []string {
	g.Log().Infof(ctx, "从内存获取所有有效的节点ID")

	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	now := time.Now()
	nodeIDs := make([]string, 0, len(nm.nodes))

	for id, entry := range nm.nodes {
		if entry == nil || now.After(entry.expireAt) {
			nm.removeNodeUnsafeLocked(id)
			continue
		}
		nodeIDs = append(nodeIDs, id)
	}

	return nodeIDs
}

// GetAllNodes 获取所有节点的列表
//
// 从内存获取所有节点ID，然后逐个获取节点信息。
// 自动清理无效的节点ID（从内存映射中移除）。
//
// Returns:
//   - []*entity.Node: 包含所有节点实体的切片
func (nm *NodeManager) GetAllNodes(ctx context.Context) []*entity.Node {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	now := time.Now()
	nodes := make([]*entity.Node, 0, len(nm.nodes))

	for id, entry := range nm.nodes {
		if entry == nil || now.After(entry.expireAt) {
			nm.removeNodeUnsafeLocked(id)
			continue
		}
		nodes = append(nodes, entry.node)
	}

	g.Log().Infof(ctx, "从内存获取所有节点信息成功: total=%d", len(nodes))
	return nodes
}

// GetAllNodeByPage 获取分页的节点列表
//
// 从内存获取所有节点ID，验证有效性后只收集当前页需要的节点。
// 自动清理无效的节点ID（从内存映射中移除）。
//
// Args:
//   - page: 页码，从1开始
//   - pageSize: 每页大小
//
// Returns:
//   - []*entity.Node: 当前页的节点列表
//   - int: 有效节点总数
func (nm *NodeManager) GetAllNodeByPage(ctx context.Context, page int, pageSize int) ([]*entity.Node, int) {
	nodeIDs := nm.getAllNodeIDs(ctx)

	if len(nodeIDs) == 0 {
		return []*entity.Node{}, 0
	}

	// 对节点ID进行排序（保证顺序一致性）
	sort.Strings(nodeIDs)

	total := len(nodeIDs)

	if total == 0 {
		return []*entity.Node{}, 0
	}

	// 计算分页范围
	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= total {
		return []*entity.Node{}, total
	}

	if end > total {
		end = total
	}

	// 收集当前页需要的节点
	pagedNodes := make([]*entity.Node, 0, end-start)

	for i := start; i < end; i++ {
		if node, exists := nm.GetNode(ctx, nodeIDs[i]); exists {
			pagedNodes = append(pagedNodes, node)
		}
	}

	return pagedNodes, total
}

// IsNodeOnline 检查指定ID的节点是否在线
//
// 通过检查节点是否存在且未过期来判断节点是否在线。
//
// Args:
//   - nodeID: 要检查的节点的唯一标识符
//
// Returns:
//   - bool: true 表示节点在线，false 表示节点不在线
func (nm *NodeManager) IsNodeOnline(ctx context.Context, nodeID string) bool {
	_, exists := nm.GetNode(ctx, nodeID)
	return exists
}

// UpdateNodeTTL 更新节点的过期时间
//
// 当节点发送心跳消息时调用此方法，延长节点在内存中的过期时间。
//
// Args:
//   - nodeID: 节点的唯一标识符
func (nm *NodeManager) UpdateNodeTTL(ctx context.Context, nodeID string) error {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	entry, exists := nm.nodes[nodeID]
	if !exists || entry == nil || nm.isExpired(entry) {
		if exists {
			nm.removeNodeUnsafeLocked(nodeID)
		}
		return fmt.Errorf("节点不存在: %s", nodeID)
	}

	entry.expireAt = time.Now().Add(nodeDefaultTTL)
	nm.nodes[nodeID] = entry

	g.Log().Infof(ctx, "节点TTL已更新: node_id=%s", nodeID)
	return nil
}

// updateNameToIDMappingLocked 更新节点名称到节点ID的映射（调用方需持有写锁）
func (nm *NodeManager) updateNameToIDMappingLocked(oldNodeName string, node *entity.Node) {
	if oldNodeName != "" && oldNodeName != node.NodeName {
		delete(nm.nameToID, oldNodeName)
	}

	nm.nameToID[node.NodeName] = node.NodeID
}

// removeNodeIDFromMappingByIDLocked 从内存映射中移除节点ID（调用方需持有写锁）
func (nm *NodeManager) removeNodeIDFromMappingByIDLocked(nodeID string) {
	for name, id := range nm.nameToID {
		if id == nodeID {
			delete(nm.nameToID, name)
		}
	}
}

// removeNodeUnsafeLocked 移除节点及其名称映射（调用方需持有写锁）
func (nm *NodeManager) removeNodeUnsafeLocked(nodeID string) {
	delete(nm.nodes, nodeID)
	nm.removeNodeIDFromMappingByIDLocked(nodeID)
}

// isExpired 判断节点是否已过期
func (nm *NodeManager) isExpired(entry *nodeEntry) bool {
	return entry == nil || time.Now().After(entry.expireAt)
}

// restoreNameToIDMapping 在内存模式下无需恢复，保留空实现保持接口一致
func (nm *NodeManager) restoreNameToIDMapping(ctx context.Context) {
	g.Log().Info(ctx, "内存模式下无需从外部恢复节点映射")
}
