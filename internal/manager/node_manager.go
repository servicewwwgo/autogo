// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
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
//   - internal/websocket/server.go - WebSocket服务器通过管理器管理节点状态
//   - internal/logic/node/node.go - 节点相关的业务逻辑
package manager

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"autogo/internal/consts"
	"autogo/internal/model/entity"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gmutex"
)

const (
	// nodeDefaultTTL 是节点的默认过期时间（30分钟）
	nodeDefaultTTL = 10 * time.Minute
	// nodeKeySeparator 是节点key中sessionID和nodeID/nodeName之间的分隔符
	nodeKeySeparator = ":"
)

// buildNodeKey 构建包含sessionID的节点key
//
// 业务逻辑：根据sessionID和nodeID构建唯一的节点key，确保不同sessionID下的相同nodeID被视为不同节点
// 实现方式：使用分隔符连接sessionID和nodeID，如果sessionID为空则只使用nodeID（向后兼容）
// 注意事项：sessionID为空时保持向后兼容，但建议所有调用都提供sessionID
func buildNodeKey(sessionID string, nodeID string) string {
	if sessionID == "" {
		return nodeID
	}
	return fmt.Sprintf("%s%s%s", sessionID, nodeKeySeparator, nodeID)
}

// buildNameKey 构建包含sessionID的节点名称key
//
// 业务逻辑：根据sessionID和nodeName构建唯一的节点名称key，确保不同sessionID下的相同nodeName被视为不同节点
// 实现方式：使用分隔符连接sessionID和nodeName，如果sessionID为空则只使用nodeName（向后兼容）
// 注意事项：sessionID为空时保持向后兼容，但建议所有调用都提供sessionID
func buildNameKey(sessionID string, nodeName string) string {
	if sessionID == "" {
		return nodeName
	}
	return fmt.Sprintf("%s%s%s", sessionID, nodeKeySeparator, nodeName)
}

// NodeManager 是节点管理器，负责管理所有浏览器节点的状态信息
//
// 业务逻辑：管理系统中所有浏览器节点的生命周期和状态信息，支持节点的注册、查询、更新和删除，
// 通过TTL机制自动检测和清理离线节点，维护节点名称到节点ID的映射关系，提供高效的节点查询功能。
// 根据sessionID区分不同会话下的节点，确保不同sessionID下的相同nodeID或nodeName被视为不同节点。
//
// 实现方式：使用内存缓存（gcache）存储节点数据，key格式为"sessionID:nodeID"，
// 使用gmap.Map维护节点名称到节点ID的映射关系，key格式为"sessionID:nodeName"，value格式为"sessionID:nodeID"，
// 使用读写锁保护并发访问，通过TTL（默认30分钟）自动管理节点过期。节点发送心跳时会更新TTL。
//
// 注意事项：
//   - 每个sessionID下的nodeID只保存一个节点，新节点会覆盖旧节点
//   - 不同sessionID下的相同nodeID被视为不同节点，互不影响
//   - 节点名称到节点ID的映射按sessionID区分，不同sessionID下的相同nodeName映射到不同的nodeID
//   - 节点超过TTL未更新会被视为离线并自动清理
//   - 所有数据存储在内存中，应用重启后数据会丢失
//   - 使用读写锁确保并发安全，读操作使用RLock，写操作使用Lock
//   - 所有方法都需要从context中获取sessionID，如果context中没有sessionID，则使用空字符串（向后兼容）
//
// 相关代码：
//   - internal/service/manager.go - GetNodeManager() 获取管理器实例
//   - internal/websocket/server.go - WebSocket服务器通过 AddNode() 注册节点，通过 UpdateNodeTTL() 更新心跳
//   - internal/logic/node/node.go - 节点相关的业务逻辑
type NodeManager struct {
	// nodes 存储节点ID到节点信息及过期时间的映射
	// key: sessionID:nodeID 格式的组合key，用于区分不同sessionID下的相同nodeID
	nodes *gcache.Cache
	// nameToID 是节点名称到节点ID的映射
	// key: sessionID:nodeName 格式的组合key，用于区分不同sessionID下的相同nodeName
	// value: sessionID:nodeID 格式的组合key，与nodes的key格式一致
	nameToID *gmap.Map
	// rwmu 是读写锁，用于保护 nameToID 的并发访问
	rwmu gmutex.RWMutex
}

// NewNodeManager 创建并返回一个新的节点管理器实例
//
// 业务逻辑：初始化节点管理器，为节点注册和查询功能做准备，确保管理器在应用启动时即可使用，
// 支持浏览器节点的生命周期管理和状态查询。
//
// 实现方式：创建空的内存缓存实例和节点名称映射表，返回的实例可以立即使用，无需额外配置。
// 使用内存存储模式，无需从外部存储恢复数据。
//
// 注意事项：
//   - 所有数据存储在内存中，应用重启后数据会丢失
//   - 返回的实例是线程安全的，可以并发使用
//   - 节点数据通过TTL自动管理过期，无需手动清理
//
// 相关代码：
//   - internal/service/manager.go - InitManagers() 函数调用此构造函数
//
// Returns:
//   - *NodeManager: 新的节点管理器实例
func NewNodeManager(ctx context.Context) *NodeManager {
	nm := &NodeManager{
		nodes:    gcache.New(),
		nameToID: gmap.New(),
	}

	// 内存模式无需从外部存储恢复，保持空映射即可
	g.Log().Info(ctx, "节点管理器已初始化（内存存储模式）")
	return nm
}

// AddNode 添加或更新节点信息
//
// 业务逻辑：当浏览器节点连接到系统时，调用此方法注册节点信息，建立节点ID和节点名称的映射关系，
// 设置节点的过期时间，确保系统能够识别和管理该节点，支持节点的动态注册和更新。
// 根据context中的sessionID区分不同会话下的节点，确保不同sessionID下的相同nodeID或nodeName被视为不同节点。
//
// 实现方式：使用写锁保护并发访问，从context中获取sessionID，构建"sessionID:nodeID"格式的key存储节点，
// 构建"sessionID:nodeName"格式的key存储名称映射，设置TTL为30分钟，
// 同步更新节点名称到节点ID的映射表（nameToID），如果节点名称已存在，新映射会覆盖旧映射。
//
// 注意事项：
//   - 每个sessionID下的nodeID只保存一个节点，新节点会覆盖旧节点
//   - 不同sessionID下的相同nodeID被视为不同节点，互不影响
//   - 节点名称到节点ID的映射按sessionID区分，不同sessionID下的相同nodeName映射到不同的nodeID
//   - TTL为30分钟，节点需要定期发送心跳（UpdateNodeTTL）来保持在线状态
//   - 使用写锁确保并发安全，但会阻塞其他读写操作
//   - context中必须包含sessionID（通过consts.CtxKeySessionID），如果不存在则使用空字符串（向后兼容）
//
// 相关代码：
//   - internal/websocket/server.go - WebSocket服务器处理节点连接时调用此方法
//   - UpdateNodeTTL() - 节点发送心跳时调用此方法更新过期时间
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

	// 从context中获取sessionID，用于区分不同sessionID下的节点
	sessionID := consts.GetSessionIDFromCtx(ctx)
	nodeKey := buildNodeKey(sessionID, nodeID)
	nameKey := buildNameKey(sessionID, node.NodeName)

	nm.nodes.Set(ctx, nodeKey, node, nodeDefaultTTL)

	nm.nameToID.Set(nameKey, nodeKey)

	g.Log().Infof(ctx, "节点已添加/更新: session_id=%s, node_id=%s, node_name=%s", sessionID, nodeID, node.NodeName)
	return nil
}

// RemoveNode 移除指定ID的节点
//
// 业务逻辑：当节点断开连接或需要手动移除节点时，调用此方法清理节点数据，
// 释放内存资源，同时删除节点名称映射关系，确保系统状态的一致性。根据context中的sessionID删除对应会话下的节点。
//
// 实现方式：使用写锁保护并发访问，从context中获取sessionID，构建"sessionID:nodeID"格式的key，
// 从内存缓存中删除节点，如果节点存在则获取节点信息，构建"sessionID:nodeName"格式的key，
// 从节点名称映射表中删除对应的映射关系，确保节点数据完全清理。
//
// 注意事项：
//   - 如果节点不存在，会返回错误
//   - 删除节点后，GetNode()和GetNodeByName()都会返回false
//   - 使用写锁，会阻塞其他读写操作
//   - 节点名称映射会被同步删除
//   - 只删除当前sessionID下的节点，不同sessionID下的相同nodeID被视为不同节点
//   - context中必须包含sessionID（通过consts.CtxKeySessionID），如果不存在则使用空字符串（向后兼容）
//
// 相关代码：
//   - internal/websocket/server.go - WebSocket服务器处理节点断开连接时调用此方法
//
// Args:
//   - nodeID: 要移除的节点的唯一标识符
func (nm *NodeManager) RemoveNode(ctx context.Context, nodeID string) error {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	// 从context中获取sessionID，用于区分不同sessionID下的节点
	sessionID := consts.GetSessionIDFromCtx(ctx)
	nodeKey := buildNodeKey(sessionID, nodeID)

	nodeEntity, err := nm.nodes.Remove(ctx, nodeKey)

	if err != nil || nodeEntity == nil {
		// 节点可能已因 TTL 从缓存过期，仍须清理 nameToID 中指向该 nodeKey 的陈旧条目，避免 nameToID 无限增长
		nm.removeNameToIDByNodeKey(nodeKey)
		return err
	}

	if result, ok := nodeEntity.Val().(*entity.Node); ok {
		nameKey := buildNameKey(sessionID, result.NodeName)
		nm.nameToID.Remove(nameKey)
	} else {
		nm.removeNameToIDByNodeKey(nodeKey)
	}

	g.Log().Infof(ctx, "节点已移除: session_id=%s, node_id=%s", sessionID, nodeID)
	return nil
}

// removeNameToIDByNodeKey 从 nameToID 中移除所有 value 等于 nodeKey 的条目（调用方需已持有写锁）
func (nm *NodeManager) removeNameToIDByNodeKey(nodeKey string) {
	var toRemove []interface{}
	nm.nameToID.Iterator(func(k, v interface{}) bool {
		if v != nil {
			if keyStr, ok := v.(string); ok && keyStr == nodeKey {
				toRemove = append(toRemove, k)
			}
		}
		return true
	})
	for _, k := range toRemove {
		nm.nameToID.Remove(k)
	}
}

// GetNode 根据节点ID获取节点信息
//
// 业务逻辑：提供节点查询接口，允许调用方根据节点ID查询节点信息，用于验证节点是否存在、
// 获取节点详细信息、检查节点在线状态等场景。根据context中的sessionID查询对应会话下的节点。
//
// 实现方式：使用读锁保护并发访问，从context中获取sessionID，构建"sessionID:nodeID"格式的key查询节点，
// 如果存在则进行类型断言并返回，如果不存在或类型不匹配则返回false，不会删除节点数据。
//
// 注意事项：
//   - 此方法不会删除节点，节点仍然保留在缓存中
//   - 使用读锁，不会阻塞其他读操作，但会阻塞写操作
//   - 如果节点已过期，会返回false
//   - 类型断言失败时返回false，不会panic
//   - 只返回当前sessionID下的节点，不同sessionID下的相同nodeID被视为不同节点
//   - context中必须包含sessionID（通过consts.CtxKeySessionID），如果不存在则使用空字符串（向后兼容）
//
// 相关代码：
//   - internal/logic/node/node.go - 节点相关的业务逻辑调用此方法查询节点
//   - internal/logic/instruction/instruction.go - 指令执行需要查询节点信息
//
// Args:
//   - nodeID: 要查询的节点的唯一标识符
//
// Returns:
//   - *entity.Node: 节点实体对象（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (nm *NodeManager) GetNode(ctx context.Context, nodeID string) (*entity.Node, bool) {
	nm.rwmu.RLock()
	defer nm.rwmu.RUnlock()

	// 从context中获取sessionID，用于区分不同sessionID下的节点
	sessionID := consts.GetSessionIDFromCtx(ctx)
	nodeKey := buildNodeKey(sessionID, nodeID)

	nodeEntity, err := nm.nodes.Get(ctx, nodeKey)

	if err != nil || nodeEntity == nil {
		return nil, false
	}

	if node, ok := nodeEntity.Val().(*entity.Node); ok {
		g.Log().Infof(ctx, "从内存获取节点信息成功: session_id=%s, node_id=%s", sessionID, nodeID)
		return node, true
	}

	g.Log().Infof(ctx, "从内存获取节点信息失败: session_id=%s, node_id=%s", sessionID, nodeID)
	return nil, false
}

// GetNodeByName 根据节点名称获取节点信息
//
// 业务逻辑：提供通过节点名称查询节点的便捷接口，允许调用方使用更友好的节点名称而非节点ID，
// 提升用户体验，支持节点名称到节点ID的快速映射查询。根据context中的sessionID查询对应会话下的节点。
//
// 实现方式：使用读锁保护并发访问，从context中获取sessionID，构建"sessionID:nodeName"格式的key，
// 从节点名称映射表（nameToID）中查找对应的"sessionID:nodeID"格式的节点key，
// 如果找到则从nodes缓存中获取节点信息并返回。
//
// 注意事项：
//   - 节点名称到节点ID的映射按sessionID区分，不同sessionID下的相同nodeName映射到不同的nodeID
//   - 如果节点名称不存在或类型转换失败，会返回false
//   - 使用读锁，不会阻塞其他读操作，但会阻塞写操作
//   - 此方法依赖于nameToID映射表，如果映射表未更新，可能返回错误结果
//   - 只返回当前sessionID下的节点，不同sessionID下的相同nodeName被视为不同节点
//   - context中必须包含sessionID（通过consts.CtxKeySessionID），如果不存在则使用空字符串（向后兼容）
//
// 相关代码：
//   - internal/logic/node/node.go - 节点相关的业务逻辑调用此方法通过名称查询节点
//   - AddNode() - 添加节点时会更新节点名称映射
//
// Args:
//   - nodeName: 要查询的节点名称
//
// Returns:
//   - *entity.Node: 节点实体对象（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (nm *NodeManager) GetNodeByName(ctx context.Context, nodeName string) (*entity.Node, bool) {
	// 从context中获取sessionID，用于区分不同sessionID下的节点
	sessionID := consts.GetSessionIDFromCtx(ctx)
	nameKey := buildNameKey(sessionID, nodeName)

	// 从内存映射中获取节点key
	nm.rwmu.RLock()
	nodeKeyEntity := nm.nameToID.Get(nameKey)
	nm.rwmu.RUnlock()

	// 将 nodeKeyEntity 类型转换成 string
	nodeKey, ok := nodeKeyEntity.(string)

	if !ok {
		g.Log().Warningf(ctx, "从内存获取节点信息失败: session_id=%s, node_name=%s", sessionID, nodeName)
		return nil, false
	}

	// 从nodes缓存中获取节点
	nm.rwmu.RLock()
	nodeEntity, err := nm.nodes.Get(ctx, nodeKey)
	nm.rwmu.RUnlock()

	if err != nil || nodeEntity == nil {
		g.Log().Warningf(ctx, "从内存获取节点信息失败: session_id=%s, node_name=%s, node_key=%s", sessionID, nodeName, nodeKey)
		return nil, false
	}

	if node, ok := nodeEntity.Val().(*entity.Node); ok {
		g.Log().Infof(ctx, "从内存获取节点信息成功: session_id=%s, node_name=%s, node_id=%s", sessionID, nodeName, node.NodeID)
		return node, true
	}

	g.Log().Warningf(ctx, "从内存获取节点信息失败: session_id=%s, node_name=%s, node_key=%s", sessionID, nodeName, nodeKey)
	return nil, false
}

// getAllNodeIDs 从内存获取所有有效的节点ID（内部方法）
//
// 业务逻辑：获取系统中所有在线节点的ID列表，用于批量操作、统计和分页查询等场景，
// 仅返回未过期的节点ID，确保返回的节点都是有效的。根据context中的sessionID过滤节点。
//
// 实现方式：使用写锁保护并发访问（因为Keys()方法可能需要写操作），从context中获取sessionID，
// 从内存缓存中获取所有key，遍历key列表，如果sessionID为空则返回所有不包含分隔符的key（向后兼容），
// 如果sessionID不为空则只返回以"sessionID:"开头的key对应的nodeID部分。
//
// 注意事项：
//   - 此方法是内部方法，不对外暴露
//   - 使用写锁，会阻塞其他读写操作
//   - 只返回有效的节点ID，已过期的节点不会包含在结果中
//   - 如果获取keys失败，返回nil
//   - 如果sessionID为空，返回所有旧格式的节点ID（向后兼容）
//   - 如果sessionID不为空，只返回当前sessionID下的节点ID
//
// 相关代码：
//   - GetAllNodeByPage() - 分页查询节点时调用此方法获取所有节点ID
//
// Returns:
//   - []string: 节点ID列表
func (nm *NodeManager) getAllNodeIDs(ctx context.Context) []string {
	// 从context中获取sessionID，用于过滤当前sessionID下的节点
	sessionID := consts.GetSessionIDFromCtx(ctx)
	g.Log().Infof(ctx, "从内存获取所有有效的节点ID: session_id=%s", sessionID)

	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	keys, err := nm.nodes.Keys(ctx)
	if err != nil || keys == nil {
		return nil
	}

	nodeIDs := make([]string, 0, len(keys))
	prefix := sessionID + nodeKeySeparator

	for _, key := range keys {
		if nodeKey, ok := key.(string); ok {
			if sessionID == "" {
				// 向后兼容：如果key不包含分隔符，直接使用；如果包含分隔符，跳过（旧格式）
				if !strings.Contains(nodeKey, nodeKeySeparator) {
					nodeIDs = append(nodeIDs, nodeKey)
				}
			} else {
				// 只返回当前sessionID下的节点
				if strings.HasPrefix(nodeKey, prefix) {
					nodeIDs = append(nodeIDs, nodeKey[len(prefix):])
				}
			}
		}
	}

	return nodeIDs
}

// GetAllNodes 获取所有节点的列表
//
// 业务逻辑：获取系统中所有在线节点的完整信息列表，用于节点管理界面、统计报表、
// 批量操作等场景，提供系统中所有节点的全局视图。根据context中的sessionID过滤节点。
//
// 实现方式：使用写锁保护并发访问，从context中获取sessionID，从内存缓存中获取所有key，
// 遍历key列表，如果sessionID为空则返回所有不包含分隔符的key对应的节点（向后兼容），
// 如果sessionID不为空则只返回以"sessionID:"开头的key对应的节点。
//
// 注意事项：
//   - 只返回有效的节点，已过期的节点不会包含在结果中
//   - 使用写锁，会阻塞其他读写操作
//   - 如果获取keys失败，返回nil
//   - 结果切片可能为空（如果没有节点）
//   - 如果sessionID为空，返回所有旧格式的节点（向后兼容）
//   - 如果sessionID不为空，只返回当前sessionID下的节点
//
// 相关代码：
//   - internal/logic/node/node.go - 节点列表查询逻辑调用此方法
//   - GetAllNodeByPage() - 分页查询节点时调用此方法获取所有节点
//
// Returns:
//   - []*entity.Node: 包含所有节点实体的切片
func (nm *NodeManager) GetAllNodes(ctx context.Context) []*entity.Node {
	// 从context中获取sessionID，用于过滤当前sessionID下的节点
	sessionID := consts.GetSessionIDFromCtx(ctx)

	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	keys, err := nm.nodes.Keys(ctx)
	if err != nil || keys == nil {
		return nil
	}

	var nodes []*entity.Node = make([]*entity.Node, 0, len(keys))
	prefix := sessionID + nodeKeySeparator

	for _, key := range keys {
		if nodeKey, ok := key.(string); ok {
			if sessionID == "" {
				// 向后兼容：如果key不包含分隔符，直接使用；如果包含分隔符，跳过（旧格式）
				if !strings.Contains(nodeKey, nodeKeySeparator) {
					if nodeEntity, err := nm.nodes.Get(ctx, nodeKey); err == nil && nodeEntity != nil {
						if node, ok := nodeEntity.Val().(*entity.Node); ok {
							nodes = append(nodes, node)
						}
					}
				}
			} else {
				// 只返回当前sessionID下的节点
				if strings.HasPrefix(nodeKey, prefix) {
					if nodeEntity, err := nm.nodes.Get(ctx, nodeKey); err == nil && nodeEntity != nil {
						if node, ok := nodeEntity.Val().(*entity.Node); ok {
							nodes = append(nodes, node)
						}
					}
				}
			}
		}
	}

	g.Log().Infof(ctx, "从内存获取所有节点信息成功: session_id=%s, total=%d", sessionID, len(nodes))
	return nodes
}

// GetAllNodeByPage 获取分页的节点列表
//
// 业务逻辑：提供分页查询功能，支持大量节点的分页展示，避免一次性加载所有节点导致性能问题，
// 适用于节点管理界面、API接口等需要分页的场景，提升用户体验和系统性能。
//
// 实现方式：调用getAllNodeIDs()获取所有节点ID，对节点ID进行排序保证顺序一致性，
// 计算分页范围（start和end），遍历当前页的节点ID，调用GetNode()获取节点信息并添加到结果列表。
//
// 注意事项：
//   - 页码从1开始，如果页码超出范围，返回空列表和总数
//   - 节点ID会进行排序，保证分页结果的顺序一致性
//   - 如果某个节点ID对应的节点不存在（可能已过期），会跳过该节点
//   - 返回的节点列表长度可能小于pageSize（如果当前页的节点不足）
//
// 相关代码：
//   - internal/logic/node/node.go - 节点列表查询逻辑调用此方法
//   - getAllNodeIDs() - 获取所有节点ID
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
// 业务逻辑：提供节点在线状态检查接口，用于验证节点是否可用、判断节点是否已断开连接等场景，
// 通过检查节点是否存在且未过期来判断节点是否在线，简化节点状态判断逻辑。
//
// 实现方式：调用GetNode()方法查询节点是否存在，如果存在则说明节点在线，如果不存在则说明节点不在线。
// 节点过期会被自动清理，因此GetNode()返回false时表示节点不在线。
//
// 注意事项：
//   - 节点超过TTL未更新会被视为离线，此方法会返回false
//   - 此方法不会修改节点数据，只是查询操作
//   - 如果节点不存在，返回false
//
// 相关代码：
//   - internal/logic/node/node.go - 节点状态检查逻辑调用此方法
//   - GetNode() - 查询节点信息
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
// 业务逻辑：当节点发送心跳消息时调用此方法，延长节点在内存中的过期时间，保持节点在线状态，
// 实现节点的存活检测机制，自动清理长时间未发送心跳的离线节点。根据context中的sessionID更新对应会话下的节点。
//
// 实现方式：使用写锁保护并发访问，从context中获取sessionID，构建"sessionID:nodeID"格式的key，
// 先检查节点是否存在，如果存在则调用UpdateExpire()方法更新节点的过期时间为30分钟，如果节点不存在则返回错误。
//
// 注意事项：
//   - 节点需要定期发送心跳（建议间隔小于30分钟），否则会被视为离线并自动清理
//   - 如果节点不存在，会返回错误
//   - 使用写锁，会阻塞其他读写操作
//   - TTL更新为30分钟，从当前时间开始计算
//   - 只更新当前sessionID下的节点，不同sessionID下的相同nodeID被视为不同节点
//   - context中必须包含sessionID（通过consts.CtxKeySessionID），如果不存在则使用空字符串（向后兼容）
//
// 相关代码：
//   - internal/websocket/server.go - WebSocket服务器处理节点心跳消息时调用此方法
//   - AddNode() - 添加节点时设置初始TTL
//
// Args:
//   - nodeID: 节点的唯一标识符
func (nm *NodeManager) UpdateNodeTTL(ctx context.Context, nodeID string) error {
	nm.rwmu.Lock()
	defer nm.rwmu.Unlock()

	// 从context中获取sessionID，用于区分不同sessionID下的节点
	sessionID := consts.GetSessionIDFromCtx(ctx)
	nodeKey := buildNodeKey(sessionID, nodeID)

	if _, err := nm.nodes.Get(ctx, nodeKey); err != nil {
		return err
	}

	nm.nodes.UpdateExpire(ctx, nodeKey, nodeDefaultTTL)

	g.Log().Infof(ctx, "节点TTL已更新: session_id=%s, node_id=%s", sessionID, nodeID)
	return nil
}
