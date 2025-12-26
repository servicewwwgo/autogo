// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 管理器使用读写锁保护内存中的数据结构，Redis 操作本身是线程安全的
package manager

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	// nodeRedisKeyPrefix 是 Redis key 的前缀，用于存储节点信息
	// 格式: "node:{nodeID}" (Redis String，每个 nodeID 只保存一个 Node)
	nodeRedisKeyPrefix = "node:"
	// nodeSetKey 是 Redis Set key，用于存储所有节点ID的集合
	// 格式: "node:set" (Redis Set，存储所有 nodeID)
	nodeSetKey = "node:set"
	// nodeDefaultTTL 是节点的默认过期时间（10分钟）
	nodeDefaultTTL = 10 * time.Minute
	// luaScriptAddNode Lua 脚本：原子性地添加节点到 Redis 和 Set，并设置过期时间
	luaScriptAddNode = `
		redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[2])
		redis.call('SADD', KEYS[2], ARGV[3])
		redis.call('EXPIRE', KEYS[2], ARGV[2])
		return 1
	`
	// luaScriptRemoveNode Lua 脚本：原子性地删除节点和从 Set 中移除
	luaScriptRemoveNode = `
		redis.call('DEL', KEYS[1])
		redis.call('SREM', KEYS[2], ARGV[1])
		return 1
	`
	// luaScriptUpdateTTL Lua 脚本：更新节点和Set的过期时间
	luaScriptUpdateTTL = `
		redis.call('EXPIRE', KEYS[1], ARGV[1])
		redis.call('EXPIRE', KEYS[2], ARGV[1])
		return 1
	`
)

// NodeManager 是节点管理器，负责管理所有浏览器节点的状态信息
//
// 功能特性:
//   - 节点数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期
//   - 每个节点只保存一个 Node 对象，新节点会覆盖旧节点
//   - 使用 Redis Set 维护所有节点ID的集合，用于快速获取节点列表
//   - 默认 TTL 为 10 分钟，节点超过 10 分钟未更新会自动过期
//   - 使用 Lua 脚本保证 Redis 操作的原子性
//   - 使用内存中的 map 维护节点名称到节点ID列表的映射，提高查询效率
//   - 内存映射的生命周期跟随节点在 Redis 的生命周期
//
// 注意: Redis 操作本身是线程安全的，但内存映射需要使用读写锁保护
type NodeManager struct {
	// nameToIDs 是节点名称到节点ID列表的映射
	// key: 节点名称，value: 节点ID列表（一个节点名称可以对应多个节点ID）
	nameToIDs map[string][]string
	// rwmu 是读写锁，用于保护 nameToIDs 的并发访问
	rwmu sync.RWMutex
}

// NewNodeManager 创建并返回一个新的节点管理器实例
//
// 返回的实例可以立即使用。
// 节点数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期，默认 TTL 为 10 分钟。
// 同时初始化内存中的节点名称到节点ID的映射，该映射的生命周期跟随节点在 Redis 的生命周期。
// 在创建时会从 Redis 恢复所有已有节点并重建内存映射，确保服务重启后内存映射与 Redis 数据一致。
//
// Returns:
//   - *NodeManager: 新的节点管理器实例
func NewNodeManager() *NodeManager {
	nm := &NodeManager{
		nameToIDs: make(map[string][]string),
	}
	// 从 Redis 恢复所有节点并重建内存映射
	nm.restoreNameToIDsMapping()
	return nm
}

// AddNode 添加或更新节点信息
//
// 将节点存储到 Redis 中，每个 nodeID 只保存一个节点（新节点会覆盖旧节点）。
// 同时将 nodeID 添加到 Redis Set 中，用于快速获取所有节点ID列表。
// 使用 Lua 脚本保证操作的原子性，设置 10 分钟的过期时间。
// 同步更新内存中的节点名称到节点ID的映射。
//
// Args:
//   - nodeID: 节点的唯一标识符
//   - node: 包含节点信息的实体对象（节点类型、ID、名称、令牌等）
//
// Returns:
//   - error: 如果操作失败则返回错误，成功则返回nil
func (nm *NodeManager) AddNode(nodeID string, node *entity.Node) error {
	ctx := nm.getCtx()
	redisKey := nodeRedisKeyPrefix + nodeID

	// 获取旧节点信息（如果存在），用于更新内存映射
	var oldNodeName string
	if oldNode, exists := nm.GetNode(nodeID); exists {
		oldNodeName = oldNode.NodeName
	}

	// 序列化为 JSON
	jsonData, err := json.Marshal(node)
	if err != nil {
		g.Log().Errorf(ctx, "序列化节点信息失败: node_id=%s, error=%v", nodeID, err)
		return fmt.Errorf("序列化节点信息失败: %w", err)
	}

	// 使用 Lua 脚本保证原子性：SET、SADD、EXPIRE 一起执行
	// 添加重试机制，提高Redis连接不稳定时的可靠性
	ttlSeconds := int64(nodeDefaultTTL.Seconds())
	maxRetries := 5 // 增加重试次数到5次
	var redisErr error
	for i := 0; i < maxRetries; i++ {
		// 在重试前先测试Redis连接（除了第一次）
		if i > 0 {
			// 测试连接是否正常
			_, pingErr := g.Redis().Do(ctx, "PING")
			if pingErr != nil {
				g.Log().Warningf(ctx, "Redis连接测试失败，等待重连: error=%v", pingErr)
				// 连接失败时等待更长时间
				time.Sleep(time.Duration(i) * 500 * time.Millisecond)
			}
		}

		_, redisErr = g.Redis().Do(ctx, "EVAL", luaScriptAddNode, 2, redisKey, nodeSetKey, string(jsonData), ttlSeconds, nodeID)
		if redisErr == nil {
			break // 成功，退出重试循环
		}
		if i < maxRetries-1 {
			// 不是最后一次重试，等待后重试
			// 递增延迟：500ms, 1000ms, 1500ms, 2000ms
			retryDelay := time.Duration(i+1) * 500 * time.Millisecond
			g.Log().Warningf(ctx, "执行 Lua 脚本失败，正在重试 (%d/%d): node_id=%s, error=%v, 延迟=%v", i+1, maxRetries, nodeID, redisErr, retryDelay)
			time.Sleep(retryDelay)
		}
	}
	if redisErr != nil {
		g.Log().Errorf(ctx, "执行 Lua 脚本失败（已重试%d次）: node_id=%s, error=%v", maxRetries, nodeID, redisErr)
		return fmt.Errorf("执行 Lua 脚本失败: %w", redisErr)
	}

	// 更新内存映射
	nm.updateNameToIDsMapping(nodeID, oldNodeName, node.NodeName)

	g.Log().Infof(ctx, "节点已添加/更新: node_id=%s, node_name=%s", nodeID, node.NodeName)
	return nil
}

// RemoveNode 移除指定ID的节点
//
// 使用 Lua 脚本保证原子性，从 Redis 中删除对应的 key，并从 Set 中移除 nodeID。
// 同步从内存映射中移除该节点ID。
//
// Args:
//   - nodeID: 要移除的节点的唯一标识符
func (nm *NodeManager) RemoveNode(nodeID string) {
	ctx := nm.getCtx()
	redisKey := nodeRedisKeyPrefix + nodeID

	// 获取节点信息（如果存在），用于更新内存映射
	var nodeName string
	if node, exists := nm.GetNode(nodeID); exists {
		nodeName = node.NodeName
	}

	// 使用 Lua 脚本保证原子性：DEL、SREM 一起执行
	_, err := g.Redis().Do(ctx, "EVAL", luaScriptRemoveNode, 2, redisKey, nodeSetKey, nodeID)
	if err != nil {
		g.Log().Errorf(ctx, "执行 Lua 脚本失败: node_id=%s, error=%v", nodeID, err)
		return
	}

	// 从内存映射中移除该节点ID
	if nodeName != "" {
		nm.removeNodeIDFromMapping(nodeID, nodeName)
	}

	g.Log().Infof(ctx, "节点已移除: node_id=%s", nodeID)
}

// GetNode 根据节点ID获取节点信息
//
// 从 Redis 中读取指定 nodeID 的节点信息。
//
// Args:
//   - nodeID: 要查询的节点的唯一标识符
//
// Returns:
//   - *entity.Node: 节点实体对象（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (nm *NodeManager) GetNode(nodeID string) (*entity.Node, bool) {
	ctx := nm.getCtx()
	redisKey := nodeRedisKeyPrefix + nodeID

	val, err := g.Redis().Get(ctx, redisKey)
	if err != nil || val == nil || val.IsEmpty() {
		return nil, false
	}

	valStr := val.String()
	if valStr == "" {
		return nil, false
	}

	var node entity.Node
	if err := json.Unmarshal([]byte(valStr), &node); err != nil {
		g.Log().Errorf(ctx, "反序列化节点信息失败: node_id=%s, error=%v", nodeID, err)
		return nil, false
	}

	return &node, true
}

// GetNodeByName 根据节点名称获取节点信息
//
// 使用内存映射快速查找节点ID，然后从 Redis 获取节点信息。
// 返回第一个匹配的节点（如果有多个节点使用相同名称）。
//
// Args:
//   - nodeName: 要查询的节点名称
//
// Returns:
//   - *entity.Node: 节点实体对象（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (nm *NodeManager) GetNodeByName(nodeName string) (*entity.Node, bool) {
	// 从内存映射中获取节点ID列表
	nm.rwmu.RLock()
	nodeIDs, exists := nm.nameToIDs[nodeName]
	nm.rwmu.RUnlock()

	if !exists || len(nodeIDs) == 0 {
		return nil, false
	}

	// 遍历节点ID列表，找到第一个有效的节点
	for _, nodeID := range nodeIDs {
		if node, exists := nm.GetNode(nodeID); exists {
			// 验证节点名称是否匹配（防止内存映射不同步）
			if node.NodeName == nodeName {
				return node, true
			}
		}
	}

	return nil, false
}

// GetNodesByName 根据节点名称获取所有匹配的节点信息
//
// 使用内存映射快速查找节点ID，然后从 Redis 获取所有匹配的节点信息。
// 返回所有匹配的节点列表（一个节点名称可以对应多个节点ID）。
//
// Args:
//   - nodeName: 要查询的节点名称
//
// Returns:
//   - []*entity.Node: 匹配的节点实体对象列表
func (nm *NodeManager) GetNodesByName(nodeName string) []*entity.Node {
	// 从内存映射中获取节点ID列表
	nm.rwmu.RLock()
	nodeIDs, exists := nm.nameToIDs[nodeName]
	nm.rwmu.RUnlock()

	if !exists || len(nodeIDs) == 0 {
		return []*entity.Node{}
	}

	// 遍历节点ID列表，收集所有有效的节点
	nodes := make([]*entity.Node, 0, len(nodeIDs))
	for _, nodeID := range nodeIDs {
		if node, exists := nm.GetNode(nodeID); exists {
			// 验证节点名称是否匹配（防止内存映射不同步）
			if node.NodeName == nodeName {
				nodes = append(nodes, node)
			}
		}
	}

	return nodes
}

// getAllNodeIDs 从 Redis Set 获取所有节点ID（内部方法）
//
// Returns:
//   - []string: 节点ID列表
func (nm *NodeManager) getAllNodeIDs() []string {
	ctx := nm.getCtx()

	val, err := g.Redis().Do(ctx, "SMEMBERS", nodeSetKey)
	if err != nil {
		g.Log().Errorf(ctx, "获取节点ID列表失败: error=%v", err)
		return []string{}
	}

	if val == nil || val.IsEmpty() {
		return []string{}
	}

	return val.Strings()
}

// GetAllNodes 获取所有节点的列表
//
// 从 Redis Set 获取所有节点ID，然后逐个获取节点信息。
// 自动清理无效的节点ID（从 Redis Set 和内存映射中移除）。
//
// Returns:
//   - []*entity.Node: 包含所有节点实体的切片
func (nm *NodeManager) GetAllNodes() []*entity.Node {
	nodeIDs := nm.getAllNodeIDs()
	if len(nodeIDs) == 0 {
		return []*entity.Node{}
	}

	// 逐个获取节点信息，同时收集无效节点ID
	nodes := make([]*entity.Node, 0, len(nodeIDs))
	invalidNodeIDs := make([]string, 0)

	for _, nodeID := range nodeIDs {
		if node, exists := nm.GetNode(nodeID); exists {
			nodes = append(nodes, node)
		} else {
			invalidNodeIDs = append(invalidNodeIDs, nodeID)
		}
	}

	// 异步清理无效节点ID
	nm.cleanupInvalidNodeIDs(invalidNodeIDs)

	return nodes
}

// GetAllNodeByPage 获取分页的节点列表
//
// 从 Redis Set 获取所有节点ID，验证有效性后只收集当前页需要的节点。
// 自动清理无效的节点ID（从 Redis Set 和内存映射中移除）。
//
// Args:
//   - page: 页码，从1开始
//   - pageSize: 每页大小
//
// Returns:
//   - []*entity.Node: 当前页的节点列表
//   - int: 有效节点总数
func (nm *NodeManager) GetAllNodeByPage(page int, pageSize int) ([]*entity.Node, int) {
	nodeIDs := nm.getAllNodeIDs()
	if len(nodeIDs) == 0 {
		return []*entity.Node{}, 0
	}

	// 对节点ID进行排序（保证顺序一致性）
	sort.Strings(nodeIDs)

	// 验证所有节点ID的有效性
	validNodeIDs := make([]string, 0, len(nodeIDs))
	invalidNodeIDs := make([]string, 0)

	ctx := nm.getCtx()
	for _, nodeID := range nodeIDs {
		redisKey := nodeRedisKeyPrefix + nodeID
		exists, err := g.Redis().Do(ctx, "EXISTS", redisKey)
		if err == nil && exists.Int() > 0 {
			validNodeIDs = append(validNodeIDs, nodeID)
		} else {
			invalidNodeIDs = append(invalidNodeIDs, nodeID)
		}
	}

	// 异步清理无效节点ID
	nm.cleanupInvalidNodeIDs(invalidNodeIDs)

	total := len(validNodeIDs)
	if total == 0 {
		return []*entity.Node{}, 0
	}

	// 计算分页范围
	start := (page - 1) * pageSize
	if start >= total {
		return []*entity.Node{}, total
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	// 收集当前页需要的节点
	pagedNodes := make([]*entity.Node, 0, end-start)
	for i := start; i < end; i++ {
		if node, exists := nm.GetNode(validNodeIDs[i]); exists {
			pagedNodes = append(pagedNodes, node)
		}
	}

	return pagedNodes, total
}

// IsNodeOnline 检查指定ID的节点是否在线
//
// 通过检查节点是否存在于 Redis 中来判断节点是否在线。
//
// Args:
//   - nodeID: 要检查的节点的唯一标识符
//
// Returns:
//   - bool: true 表示节点在线，false 表示节点不在线
func (nm *NodeManager) IsNodeOnline(nodeID string) bool {
	ctx := nm.getCtx()
	redisKey := nodeRedisKeyPrefix + nodeID

	exists, err := g.Redis().Do(ctx, "EXISTS", redisKey)
	if err != nil {
		g.Log().Errorf(ctx, "检查节点是否存在失败: node_id=%s, error=%v", nodeID, err)
		return false
	}

	return exists.Int() > 0
}

// UpdateNodeTTL 更新节点的过期时间
//
// 当节点发送心跳消息时调用此方法，延长节点在 Redis 中的过期时间。
// 使用 Lua 脚本保证原子性，同时更新节点数据和Set的过期时间。
//
// Args:
//   - nodeID: 节点的唯一标识符
func (nm *NodeManager) UpdateNodeTTL(nodeID string) {
	ctx := nm.getCtx()
	redisKey := nodeRedisKeyPrefix + nodeID

	// 先检查节点是否存在
	exists, err := g.Redis().Do(ctx, "EXISTS", redisKey)
	if err != nil {
		g.Log().Errorf(ctx, "检查节点是否存在失败: node_id=%s, error=%v", nodeID, err)
		return
	}

	if exists.Int() == 0 {
		// 节点不存在，不更新TTL
		return
	}

	// 使用 Lua 脚本保证原子性：同时更新节点和Set的过期时间
	ttlSeconds := int64(nodeDefaultTTL.Seconds())
	_, err = g.Redis().Do(ctx, "EVAL", luaScriptUpdateTTL, 2, redisKey, nodeSetKey, ttlSeconds)
	if err != nil {
		g.Log().Errorf(ctx, "更新节点TTL失败: node_id=%s, error=%v", nodeID, err)
		return
	}

	g.Log().Debugf(ctx, "节点TTL已更新: node_id=%s", nodeID)
}

// updateNameToIDsMapping 更新节点名称到节点ID的映射
//
// 当节点添加或更新时调用此方法，同步更新内存映射。
// 如果节点名称改变，先从旧名称的映射中移除该节点ID，然后添加到新名称的映射中。
//
// Args:
//   - nodeID: 节点的唯一标识符
//   - oldNodeName: 旧的节点名称（如果为空，表示是新节点）
//   - newNodeName: 新的节点名称
func (nm *NodeManager) updateNameToIDsMapping(nodeID string, oldNodeName string, newNodeName string) {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	// 如果节点名称改变，先从旧名称的映射中移除该节点ID
	if oldNodeName != "" && oldNodeName != newNodeName {
		nm.removeNodeIDFromSlice(oldNodeName, nodeID)
	}

	// 如果新节点名称不为空，添加到新名称的映射中
	if newNodeName != "" {
		// 检查节点ID是否已存在于映射中
		if nodeIDs, exists := nm.nameToIDs[newNodeName]; exists {
			// 检查是否已存在该节点ID
			for _, id := range nodeIDs {
				if id == nodeID {
					return // 已存在，无需添加
				}
			}
			// 不存在，添加到列表中
			nm.nameToIDs[newNodeName] = append(nodeIDs, nodeID)
		} else {
			// 创建新的映射
			nm.nameToIDs[newNodeName] = []string{nodeID}
		}
	}
}

// removeNodeIDFromSlice 从指定节点名称的映射中移除节点ID（内部方法，需要持有锁）
//
// Args:
//   - nodeName: 节点名称
//   - nodeID: 要移除的节点ID
func (nm *NodeManager) removeNodeIDFromSlice(nodeName string, nodeID string) {
	nodeIDs, exists := nm.nameToIDs[nodeName]
	if !exists {
		return
	}

	newIDs := make([]string, 0, len(nodeIDs))
	for _, id := range nodeIDs {
		if id != nodeID {
			newIDs = append(newIDs, id)
		}
	}

	if len(newIDs) == 0 {
		delete(nm.nameToIDs, nodeName)
	} else {
		nm.nameToIDs[nodeName] = newIDs
	}
}

// removeNodeIDFromMapping 从内存映射中移除节点ID
//
// 当节点删除时调用此方法，从指定节点名称的映射中移除该节点ID。
//
// Args:
//   - nodeID: 要移除的节点的唯一标识符
//   - nodeName: 节点名称
func (nm *NodeManager) removeNodeIDFromMapping(nodeID string, nodeName string) {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()
	nm.removeNodeIDFromSlice(nodeName, nodeID)
}

// cleanupInvalidNodeIDs 清理无效的节点ID
//
// 异步清理无效的节点ID，从 Redis Set 和内存映射中移除。
// 当节点过期或无效时调用此方法。
//
// Args:
//   - invalidNodeIDs: 要清理的节点ID列表
func (nm *NodeManager) cleanupInvalidNodeIDs(invalidNodeIDs []string) {
	if len(invalidNodeIDs) == 0 {
		return
	}

	go func() {
		ctx := nm.getCtx()
		for _, nodeID := range invalidNodeIDs {
			// 从 Redis Set 中移除
			_, err := g.Redis().Do(ctx, "SREM", nodeSetKey, nodeID)
			if err != nil {
				g.Log().Warningf(ctx, "清理无效节点ID失败: node_id=%s, error=%v", nodeID, err)
			}
			// 从内存映射中移除
			nm.removeNodeIDFromMappingByID(nodeID)
		}
	}()
}

// removeNodeIDFromMappingByID 从内存映射中移除节点ID（通过节点ID查找）
//
// 遍历所有节点名称的映射，查找并移除指定的节点ID。
// 用于清理Redis中已过期但内存映射中仍存在的节点ID。
//
// Args:
//   - nodeID: 要移除的节点的唯一标识符
func (nm *NodeManager) removeNodeIDFromMappingByID(nodeID string) {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	// 遍历所有节点名称的映射，查找并移除该节点ID
	for nodeName, nodeIDs := range nm.nameToIDs {
		newIDs := make([]string, 0, len(nodeIDs))
		for _, id := range nodeIDs {
			if id != nodeID {
				newIDs = append(newIDs, id)
			}
		}
		// 如果找到了该节点ID，更新映射
		if len(newIDs) != len(nodeIDs) {
			if len(newIDs) == 0 {
				delete(nm.nameToIDs, nodeName)
			} else {
				nm.nameToIDs[nodeName] = newIDs
			}
			// 一个节点ID只对应一个节点名称，找到后退出
			break
		}
	}
}

// restoreNameToIDsMapping 从 Redis 恢复所有节点并重建内存映射
//
// 在服务启动时调用，确保内存映射与 Redis 中的数据一致。
// 如果 Redis 中没有节点数据或恢复失败，内存映射将保持为空。
// 先获取所有节点数据，然后加锁更新内存映射，减少锁持有时间。
func (nm *NodeManager) restoreNameToIDsMapping() {
	ctx := nm.getCtx()

	// 从 Redis Set 获取所有节点ID
	nodeIDs := nm.getAllNodeIDs()
	if len(nodeIDs) == 0 {
		g.Log().Infof(ctx, "Redis 中没有节点数据，内存映射保持为空")
		return
	}

	// 先获取所有节点信息（不加锁，避免长时间持有锁）
	nodeMap := make(map[string]*entity.Node) // key: nodeID, value: node
	for _, nodeID := range nodeIDs {
		if node, exists := nm.GetNode(nodeID); exists {
			nodeMap[nodeID] = node
		}
	}

	// 重建内存映射（加锁更新）
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	restoredCount := 0
	for nodeID, node := range nodeMap {
		nodeName := node.NodeName
		if nodeName != "" {
			if nodeIDs, exists := nm.nameToIDs[nodeName]; exists {
				// 检查是否已存在该节点ID
				found := false
				for _, id := range nodeIDs {
					if id == nodeID {
						found = true
						break
					}
				}
				if !found {
					nm.nameToIDs[nodeName] = append(nodeIDs, nodeID)
					restoredCount++
				}
			} else {
				// 创建新的映射
				nm.nameToIDs[nodeName] = []string{nodeID}
				restoredCount++
			}
		}
	}

	g.Log().Infof(ctx, "从 Redis 恢复节点内存映射完成: 恢复节点数=%d, 总节点数=%d", restoredCount, len(nodeIDs))
}

// getCtx 获取上下文对象，用于日志记录
func (nm *NodeManager) getCtx() context.Context {
	return context.Background()
}
