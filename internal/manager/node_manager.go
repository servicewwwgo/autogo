// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 管理器使用读写锁保护内存中的数据结构，Redis 操作本身是线程安全的
package manager

import (
	"context"
	"encoding/json"
	"sort"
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
//
// 注意: 不再使用内存中的 map，所有数据存储在 Redis 中，Redis 操作本身是线程安全的
type NodeManager struct {
}

// NewNodeManager 创建并返回一个新的节点管理器实例
//
// 返回的实例可以立即使用。
// 节点数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期，默认 TTL 为 10 分钟。
//
// Returns:
//   - *NodeManager: 新的节点管理器实例
func NewNodeManager() *NodeManager {
	return &NodeManager{}
}

// AddNode 添加或更新节点信息
//
// 将节点存储到 Redis 中，每个 nodeID 只保存一个节点（新节点会覆盖旧节点）。
// 同时将 nodeID 添加到 Redis Set 中，用于快速获取所有节点ID列表。
// 使用 Lua 脚本保证操作的原子性，设置 10 分钟的过期时间。
//
// Args:
//   - nodeID: 节点的唯一标识符
//   - node: 包含节点信息的实体对象（节点类型、ID、名称、令牌等）
func (nm *NodeManager) AddNode(nodeID string, node *entity.Node) {
	ctx := nm.getCtx()
	redisKey := nodeRedisKeyPrefix + nodeID

	// 序列化为 JSON
	jsonData, err := json.Marshal(node)
	if err != nil {
		g.Log().Errorf(ctx, "序列化节点信息失败: node_id=%s, error=%v", nodeID, err)
		return
	}

	// 使用 Lua 脚本保证原子性：SET、SADD、EXPIRE 一起执行
	ttlSeconds := int64(nodeDefaultTTL.Seconds())
	_, err = g.Redis().Do(ctx, "EVAL", luaScriptAddNode, 2, redisKey, nodeSetKey, string(jsonData), ttlSeconds, nodeID)
	if err != nil {
		g.Log().Errorf(ctx, "执行 Lua 脚本失败: node_id=%s, error=%v", nodeID, err)
		return
	}

	g.Log().Infof(ctx, "节点已添加/更新: node_id=%s, node_name=%s", nodeID, node.NodeName)
}

// RemoveNode 移除指定ID的节点
//
// 使用 Lua 脚本保证原子性，从 Redis 中删除对应的 key，并从 Set 中移除 nodeID。
//
// Args:
//   - nodeID: 要移除的节点的唯一标识符
func (nm *NodeManager) RemoveNode(nodeID string) {
	ctx := nm.getCtx()
	redisKey := nodeRedisKeyPrefix + nodeID

	// 使用 Lua 脚本保证原子性：DEL、SREM 一起执行
	_, err := g.Redis().Do(ctx, "EVAL", luaScriptRemoveNode, 2, redisKey, nodeSetKey, nodeID)
	if err != nil {
		g.Log().Errorf(ctx, "执行 Lua 脚本失败: node_id=%s, error=%v", nodeID, err)
		return
	}

	g.Log().Infof(ctx, "节点已移除: node_id=%s", nodeID)
}

// GetNode 根据节点ID获取节点信息
//
// 从 Redis 中读取指定 nodeID 的节点信息。
// 注意：此方法只访问 Redis，不需要锁保护。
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

	// 从 Redis 获取值（GET 命令）
	val, err := g.Redis().Get(ctx, redisKey)
	if err != nil || val == nil || val.IsEmpty() {
		return nil, false
	}

	// 获取字符串值
	valStr := val.String()
	if valStr == "" {
		return nil, false
	}

	// 反序列化为 Node
	var node entity.Node
	if err := json.Unmarshal([]byte(valStr), &node); err != nil {
		g.Log().Errorf(ctx, "反序列化节点信息失败: node_id=%s, error=%v", nodeID, err)
		return nil, false
	}

	return &node, true
}

// GetNodeByName 根据节点名称获取节点信息
//
// 从 Redis Set 获取所有节点ID，然后逐个检查节点名称，找到匹配的节点。
// 注意：此方法只访问 Redis，不需要锁保护。
//
// Args:
//   - nodeName: 要查询的节点名称
//
// Returns:
//   - *entity.Node: 节点实体对象（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (nm *NodeManager) GetNodeByName(nodeName string) (*entity.Node, bool) {
	// 获取所有节点ID
	nodeIDs := nm.getAllNodeIDs()
	if len(nodeIDs) == 0 {
		return nil, false
	}

	// 遍历所有节点，查找匹配的节点名称
	for _, nodeID := range nodeIDs {
		node, exists := nm.GetNode(nodeID)
		if exists && node.NodeName == nodeName {
			return node, true
		}
	}

	return nil, false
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
// 注意：此方法只访问 Redis，不需要锁保护。
//
// Returns:
//   - []*entity.Node: 包含所有节点实体的切片
func (nm *NodeManager) GetAllNodes() []*entity.Node {
	nodeIDs := nm.getAllNodeIDs()
	if len(nodeIDs) == 0 {
		return []*entity.Node{}
	}

	// 逐个获取节点信息，同时清理Set中的无效节点ID
	nodes := make([]*entity.Node, 0, len(nodeIDs))
	invalidNodeIDs := make([]string, 0)

	for _, nodeID := range nodeIDs {
		if node, exists := nm.GetNode(nodeID); exists {
			nodes = append(nodes, node)
		} else {
			// 节点数据不存在，记录无效节点ID
			invalidNodeIDs = append(invalidNodeIDs, nodeID)
		}
	}

	// 清理Set中的无效节点ID（异步执行，不阻塞返回）
	if len(invalidNodeIDs) > 0 {
		go func() {
			ctx := nm.getCtx()
			for _, invalidNodeID := range invalidNodeIDs {
				_, err := g.Redis().Do(ctx, "SREM", nodeSetKey, invalidNodeID)
				if err != nil {
					g.Log().Warningf(ctx, "清理无效节点ID失败: node_id=%s, error=%v", invalidNodeID, err)
				}
			}
		}()
	}

	return nodes
}

// GetAllNodeByPage 获取分页的节点列表
//
// 从 Redis Set 获取所有节点ID，验证有效性后只收集当前页需要的节点。
// 注意：此方法只访问 Redis，不需要锁保护。
//
// Args:
//   - page: 页码，从1开始
//   - pageSize: 每页大小
//
// Returns:
//   - []*entity.Node: 当前页的节点列表
//   - int: 有效节点总数
func (nm *NodeManager) GetAllNodeByPage(page int, pageSize int) ([]*entity.Node, int) {
	// 获取所有节点ID
	nodeIDs := nm.getAllNodeIDs()
	if len(nodeIDs) == 0 {
		return []*entity.Node{}, 0
	}

	// 对节点ID进行排序（保证顺序一致性）
	sort.Strings(nodeIDs)

	// 验证所有节点ID的有效性，并收集有效节点ID
	validNodeIDs := make([]string, 0, len(nodeIDs))
	invalidNodeIDs := make([]string, 0)

	for _, nodeID := range nodeIDs {
		// 检查节点是否存在（使用EXISTS命令，比GetNode更高效）
		ctx := nm.getCtx()
		redisKey := nodeRedisKeyPrefix + nodeID
		exists, err := g.Redis().Do(ctx, "EXISTS", redisKey)
		if err == nil && exists.Int() > 0 {
			validNodeIDs = append(validNodeIDs, nodeID)
		} else {
			invalidNodeIDs = append(invalidNodeIDs, nodeID)
		}
	}

	// 清理Set中的无效节点ID（异步执行，不阻塞返回）
	if len(invalidNodeIDs) > 0 {
		go func() {
			ctx := nm.getCtx()
			for _, invalidNodeID := range invalidNodeIDs {
				_, err := g.Redis().Do(ctx, "SREM", nodeSetKey, invalidNodeID)
				if err != nil {
					g.Log().Warningf(ctx, "清理无效节点ID失败: node_id=%s, error=%v", invalidNodeID, err)
				}
			}
		}()
	}

	total := len(validNodeIDs)
	if total == 0 {
		return []*entity.Node{}, 0
	}

	// 计算分页范围
	start := (page - 1) * pageSize
	end := start + pageSize

	// 如果起始位置超出范围，返回空列表
	if start >= total {
		return []*entity.Node{}, total
	}

	// 如果结束位置超出范围，调整到实际结束位置
	if end > total {
		end = total
	}

	// 只收集当前页需要的节点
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
// 注意：此方法只访问 Redis，不需要锁保护。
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

// getCtx 获取上下文对象，用于日志记录
func (nm *NodeManager) getCtx() context.Context {
	return context.Background()
}
