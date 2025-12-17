// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 管理器使用读写锁保护内存中的数据结构，Redis 操作本身是线程安全的
package manager

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	// tabRedisKeyPrefix 是 Redis key 的前缀，用于存储标签页信息
	// 格式: "tab:{nodeID}:{tabID}" (Redis String，每个 nodeID+tabID 组合只保存一个 Tab)
	tabRedisKeyPrefix = "tab:"
	// tabSetKeyPrefix 是 Redis Set key 的前缀，用于存储每个节点的标签页ID集合
	// 格式: "tab:{nodeID}:set" (Redis Set，存储某个节点下的所有 tabID)
	tabSetKeyPrefix = "tab:"
	// tabNodeSetKey 是 Redis Set key，用于存储所有有标签页的节点ID集合
	// 格式: "tab:node:set" (Redis Set，存储所有有标签页的 nodeID)
	tabNodeSetKey = "tab:node:set"
	// tabDefaultTTL 是标签页的默认过期时间（10分钟）
	tabDefaultTTL = 10 * time.Minute
	// luaScriptAddTab Lua 脚本：原子性地添加标签页到 Redis 和 Set，并设置过期时间
	luaScriptAddTab = `
		local tabKey = KEYS[1]
		local nodeSetKey = KEYS[2]
		local tabSetKey = KEYS[3]
		local tabData = ARGV[1]
		local ttl = ARGV[2]
		local nodeID = ARGV[3]
		local tabID = ARGV[4]
		
		redis.call('SET', tabKey, tabData, 'EX', ttl)
		redis.call('SADD', tabSetKey, tabID)
		redis.call('EXPIRE', tabSetKey, ttl)
		redis.call('SADD', nodeSetKey, nodeID)
		redis.call('EXPIRE', nodeSetKey, ttl)
		return 1
	`
	// luaScriptRemoveTab Lua 脚本：原子性地删除标签页和从 Set 中移除
	luaScriptRemoveTab = `
		local tabKey = KEYS[1]
		local nodeSetKey = KEYS[2]
		local tabSetKey = KEYS[3]
		local nodeID = ARGV[1]
		local tabID = ARGV[2]
		
		redis.call('DEL', tabKey)
		redis.call('SREM', tabSetKey, tabID)
		
		-- 如果该节点没有标签页了，从节点集合中移除
		local tabCount = redis.call('SCARD', tabSetKey)
		if tabCount == 0 then
			redis.call('SREM', nodeSetKey, nodeID)
			redis.call('DEL', tabSetKey)
		end
		return 1
	`
	// luaScriptRemoveNodeTabs Lua 脚本：原子性地删除节点的所有标签页
	luaScriptRemoveNodeTabs = `
		local nodeSetKey = KEYS[1]
		local tabSetKey = KEYS[2]
		local nodeID = ARGV[1]
		
		-- 获取该节点的所有标签页ID
		local tabIDs = redis.call('SMEMBERS', tabSetKey)
		
		-- 删除所有标签页
		for i = 1, #tabIDs do
			local tabKey = 'tab:' .. nodeID .. ':' .. tabIDs[i]
			redis.call('DEL', tabKey)
		end
		
		-- 删除标签页集合和节点集合
		redis.call('DEL', tabSetKey)
		redis.call('SREM', nodeSetKey, nodeID)
		return #tabIDs
	`
)

// TabManager 是标签页管理器，负责管理所有浏览器标签页的状态信息
//
// 功能特性:
//   - 标签页数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期
//   - 每个 nodeID+tabID 组合只保存一个 Tab 对象，新标签页会覆盖旧标签页
//   - 使用 Redis Set 维护每个节点的标签页ID集合，用于快速获取节点下的所有标签页
//   - 使用 Redis Set 维护所有有标签页的节点ID集合，用于快速获取节点列表
//   - 默认 TTL 为 10 分钟，标签页超过 10 分钟未更新会自动过期
//   - 使用 Lua 脚本保证 Redis 操作的原子性
//
// 注意: 不再使用内存中的 map，所有数据存储在 Redis 中，Redis 操作本身是线程安全的
type TabManager struct {
}

// NewTabManager 创建并返回一个新的标签页管理器实例
//
// 返回的实例可以立即使用。
// 标签页数据存储在 Redis 中，使用 Redis TTL 功能自动管理过期，默认 TTL 为 10 分钟。
//
// Returns:
//   - *TabManager: 新的标签页管理器实例
func NewTabManager() *TabManager {
	return &TabManager{}
}

// AddTab 添加或更新标签页信息
//
// 将标签页存储到 Redis 中，每个 nodeID+tabID 组合只保存一个标签页（新标签页会覆盖旧标签页）。
// 同时将 tabID 添加到节点的标签页ID集合中，将 nodeID 添加到节点集合中。
// 使用 Lua 脚本保证操作的原子性，设置 10 分钟的过期时间。
//
// Args:
//   - nodeID: 节点ID，标识标签页所属的节点
//   - tab: 包含标签页信息的实体对象（标签页ID、索引、URL等）
func (tm *TabManager) AddTab(nodeID string, tab *entity.Tab) {
	ctx := tm.getCtx()
	tabKey := tabRedisKeyPrefix + nodeID + ":" + strconv.Itoa(tab.TabID)
	tabSetKey := tabSetKeyPrefix + nodeID + ":set"

	// 序列化为 JSON
	jsonData, err := json.Marshal(tab)
	if err != nil {
		g.Log().Errorf(ctx, "序列化标签页信息失败: node_id=%s, tab_id=%d, error=%v", nodeID, tab.TabID, err)
		return
	}

	// 使用 Lua 脚本保证原子性：SET、SADD、EXPIRE 一起执行
	ttlSeconds := int64(tabDefaultTTL.Seconds())
	_, err = g.Redis().Do(ctx, "EVAL", luaScriptAddTab, 3, tabKey, tabNodeSetKey, tabSetKey, string(jsonData), ttlSeconds, nodeID, strconv.Itoa(tab.TabID))
	if err != nil {
		g.Log().Errorf(ctx, "执行 Lua 脚本失败: node_id=%s, tab_id=%d, error=%v", nodeID, tab.TabID, err)
		return
	}

	g.Log().Infof(ctx, "标签页已添加/更新: node_id=%s, tab_id=%d, url=%s", nodeID, tab.TabID, tab.URL)
}

// RemoveTab 移除指定节点的指定标签页
//
// 使用 Lua 脚本保证原子性，从 Redis 中删除对应的 key，并从 Set 中移除 tabID。
// 如果删除后节点下没有标签页了，则同时从节点集合中移除 nodeID。
//
// Args:
//   - nodeID: 节点ID，标识标签页所属的节点
//   - tabID: 要移除的标签页ID
func (tm *TabManager) RemoveTab(nodeID string, tabID int) {
	ctx := tm.getCtx()
	tabKey := tabRedisKeyPrefix + nodeID + ":" + strconv.Itoa(tabID)
	tabSetKey := tabSetKeyPrefix + nodeID + ":set"

	// 使用 Lua 脚本保证原子性：DEL、SREM 一起执行
	_, err := g.Redis().Do(ctx, "EVAL", luaScriptRemoveTab, 3, tabKey, tabNodeSetKey, tabSetKey, nodeID, strconv.Itoa(tabID))
	if err != nil {
		g.Log().Errorf(ctx, "执行 Lua 脚本失败: node_id=%s, tab_id=%d, error=%v", nodeID, tabID, err)
		return
	}

	g.Log().Infof(ctx, "标签页已移除: node_id=%s, tab_id=%d", nodeID, tabID)
}

// RemoveNode 移除指定节点的所有标签页
//
// 当节点断开连接时调用此方法，清理该节点下的所有标签页。
// 使用 Lua 脚本保证原子性，删除该节点的所有标签页和相关的 Set。
//
// Args:
//   - nodeID: 要移除的节点ID
func (tm *TabManager) RemoveNode(nodeID string) {
	ctx := tm.getCtx()
	tabSetKey := tabSetKeyPrefix + nodeID + ":set"

	// 使用 Lua 脚本保证原子性：删除所有标签页和 Set
	result, err := g.Redis().Do(ctx, "EVAL", luaScriptRemoveNodeTabs, 2, tabNodeSetKey, tabSetKey, nodeID)
	if err != nil {
		g.Log().Errorf(ctx, "执行 Lua 脚本失败: node_id=%s, error=%v", nodeID, err)
		return
	}

	tabCount := result.Int()
	g.Log().Infof(ctx, "节点所有标签页已移除: node_id=%s, removed_tab_count=%d", nodeID, tabCount)
}

// GetTab 根据节点ID和标签页ID获取标签页信息
//
// 从 Redis 中读取指定 nodeID 和 tabID 的标签页信息。
// 注意：此方法只访问 Redis，不需要锁保护。
//
// Args:
//   - nodeID: 节点ID，标识标签页所属的节点
//   - tabID: 要查询的标签页ID
//
// Returns:
//   - *entity.Tab: 标签页实体对象（如果存在）
//   - bool: 是否存在标志（true 表示存在，false 表示不存在）
func (tm *TabManager) GetTab(nodeID string, tabID int) (*entity.Tab, bool) {
	ctx := tm.getCtx()
	tabKey := tabRedisKeyPrefix + nodeID + ":" + strconv.Itoa(tabID)

	// 从 Redis 获取值（GET 命令）
	val, err := g.Redis().Get(ctx, tabKey)
	if err != nil || val == nil || val.IsEmpty() {
		return nil, false
	}

	// 获取字符串值
	valStr := val.String()
	if valStr == "" {
		return nil, false
	}

	// 反序列化为 Tab
	var tab entity.Tab
	if err := json.Unmarshal([]byte(valStr), &tab); err != nil {
		g.Log().Errorf(ctx, "反序列化标签页信息失败: node_id=%s, tab_id=%d, error=%v", nodeID, tabID, err)
		return nil, false
	}

	g.Log().Infof(ctx, "获取标签页信息成功: node_id=%s, tab_id=%d, url=%s", nodeID, tabID, tab.URL)
	return &tab, true
}

// GetNodeTabs 获取指定节点的所有标签页列表
//
// 从 Redis Set 获取该节点的所有标签页ID，然后逐个获取标签页信息。
// 注意：此方法只访问 Redis，不需要锁保护。
//
// Args:
//   - nodeID: 节点ID，要查询的节点
//
// Returns:
//   - []*entity.Tab: 包含该节点所有标签页实体的切片
func (tm *TabManager) GetNodeTabs(nodeID string) []*entity.Tab {
	ctx := tm.getCtx()
	tabSetKey := tabSetKeyPrefix + nodeID + ":set"

	// 从 Redis Set 获取该节点的所有标签页ID
	val, err := g.Redis().Do(ctx, "SMEMBERS", tabSetKey)
	if err != nil {
		g.Log().Errorf(ctx, "获取节点标签页ID列表失败: node_id=%s, error=%v", nodeID, err)
		return []*entity.Tab{}
	}

	if val == nil || val.IsEmpty() {
		return []*entity.Tab{}
	}

	tabIDStrs := val.Strings()
	if len(tabIDStrs) == 0 {
		return []*entity.Tab{}
	}

	// 逐个获取标签页信息
	tabs := make([]*entity.Tab, 0, len(tabIDStrs))
	for _, tabIDStr := range tabIDStrs {
		tabID, err := strconv.Atoi(tabIDStr)
		if err != nil {
			g.Log().Warningf(ctx, "标签页ID格式错误: node_id=%s, tab_id=%s, error=%v", nodeID, tabIDStr, err)
			continue
		}
		if tab, exists := tm.GetTab(nodeID, tabID); exists {
			tabs = append(tabs, tab)
		}
	}

	g.Log().Infof(ctx, "获取节点标签页列表成功: node_id=%s, tab_count=%d", nodeID, len(tabs))
	return tabs
}

// GetAllTabs 获取所有节点的所有标签页列表
//
// 从 Redis Set 获取所有有标签页的节点ID，然后逐个获取每个节点的标签页。
// 注意：此方法只访问 Redis，不需要锁保护。
//
// Returns:
//   - []*entity.Tab: 包含所有标签页实体的切片
func (tm *TabManager) GetAllTabs() []*entity.Tab {
	ctx := tm.getCtx()

	// 从 Redis Set 获取所有有标签页的节点ID
	val, err := g.Redis().Do(ctx, "SMEMBERS", tabNodeSetKey)
	if err != nil {
		g.Log().Errorf(ctx, "获取节点ID列表失败: error=%v", err)
		return []*entity.Tab{}
	}

	if val == nil || val.IsEmpty() {
		return []*entity.Tab{}
	}

	nodeIDs := val.Strings()
	if len(nodeIDs) == 0 {
		return []*entity.Tab{}
	}

	// 遍历所有节点，收集所有标签页
	tabs := make([]*entity.Tab, 0)
	for _, nodeID := range nodeIDs {
		nodeTabs := tm.GetNodeTabs(nodeID)
		tabs = append(tabs, nodeTabs...)
	}

	g.Log().Infof(ctx, "获取所有标签页列表成功: node_count=%d, total_tab_count=%d", len(nodeIDs), len(tabs))
	return tabs
}

// getCtx 获取上下文对象，用于日志记录
//
// Returns:
//   - context.Context: 后台上下文，供日志记录函数使用
func (tm *TabManager) getCtx() context.Context {
	return context.Background()
}
