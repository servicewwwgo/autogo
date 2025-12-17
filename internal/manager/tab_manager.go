// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// Redis 操作本身是线程安全的，不需要额外的锁保护
package manager

import (
	"context"
	"encoding/json"
	"strconv"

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
	// luaScriptAddTab Lua 脚本：原子性地添加标签页到 Redis 和 Set
	luaScriptAddTab = `
		redis.call('SET', KEYS[1], ARGV[1])
		redis.call('SADD', KEYS[3], ARGV[3])
		redis.call('SADD', KEYS[2], ARGV[2])
		return 1
	`
	// luaScriptRemoveTab Lua 脚本：原子性地删除标签页和从 Set 中移除
	luaScriptRemoveTab = `
		redis.call('DEL', KEYS[1])
		redis.call('SREM', KEYS[3], ARGV[2])
		if redis.call('SCARD', KEYS[3]) == 0 then
			redis.call('SREM', KEYS[2], ARGV[1])
			redis.call('DEL', KEYS[3])
		end
		return 1
	`
	// luaScriptRemoveNodeTabs Lua 脚本：原子性地删除节点的所有标签页
	luaScriptRemoveNodeTabs = `
		local tabIDs = redis.call('SMEMBERS', KEYS[2])
		for i = 1, #tabIDs do
			redis.call('DEL', 'tab:' .. ARGV[1] .. ':' .. tabIDs[i])
		end
		redis.call('DEL', KEYS[2])
		redis.call('SREM', KEYS[1], ARGV[1])
		return #tabIDs
	`
)

// TabManager 是标签页管理器，负责管理所有浏览器标签页的状态信息
//
// 功能特性:
//   - 标签页数据存储在 Redis 中，持久化保存，不会自动过期
//   - 每个 nodeID+tabID 组合只保存一个 Tab 对象，新标签页会覆盖旧标签页
//   - 使用 Redis Set 维护每个节点的标签页ID集合，用于快速获取节点下的所有标签页
//   - 使用 Redis Set 维护所有有标签页的节点ID集合，用于快速获取节点列表
//   - 使用 Lua 脚本保证 Redis 操作的原子性
//
// 数据存储结构:
//   - 标签页数据: "tab:{nodeID}:{tabID}" -> JSON(Tab)
//   - 节点标签页集合: "tab:{nodeID}:set" -> Set(tabID...)
//   - 所有节点集合: "tab:node:set" -> Set(nodeID...)
//
// 注意: 所有数据存储在 Redis 中，Redis 操作本身是线程安全的，不需要额外的锁保护
type TabManager struct {
}

// NewTabManager 创建并返回一个新的标签页管理器实例
func NewTabManager() *TabManager {
	return &TabManager{}
}

// AddTab 添加或更新标签页信息
func (tm *TabManager) AddTab(nodeID string, tab *entity.Tab) {
	ctx := tm.getCtx()
	tabKey := tabRedisKeyPrefix + nodeID + ":" + strconv.Itoa(tab.TabID)
	tabSetKey := tabSetKeyPrefix + nodeID + ":set"

	jsonData, err := json.Marshal(tab)
	if err != nil {
		g.Log().Errorf(ctx, "序列化标签页信息失败: node_id=%s, tab_id=%d, error=%v", nodeID, tab.TabID, err)
		return
	}

	_, err = g.Redis().Do(ctx, "EVAL", luaScriptAddTab, 3, tabKey, tabNodeSetKey, tabSetKey, string(jsonData), nodeID, strconv.Itoa(tab.TabID))
	if err != nil {
		g.Log().Errorf(ctx, "添加标签页失败: node_id=%s, tab_id=%d, error=%v", nodeID, tab.TabID, err)
	}
}

// RemoveTab 移除指定节点的指定标签页
func (tm *TabManager) RemoveTab(nodeID string, tabID int) {
	ctx := tm.getCtx()
	tabKey := tabRedisKeyPrefix + nodeID + ":" + strconv.Itoa(tabID)
	tabSetKey := tabSetKeyPrefix + nodeID + ":set"

	_, err := g.Redis().Do(ctx, "EVAL", luaScriptRemoveTab, 3, tabKey, tabNodeSetKey, tabSetKey, nodeID, strconv.Itoa(tabID))
	if err != nil {
		g.Log().Errorf(ctx, "移除标签页失败: node_id=%s, tab_id=%d, error=%v", nodeID, tabID, err)
	}
}

// RemoveNode 移除指定节点的所有标签页
func (tm *TabManager) RemoveNode(nodeID string) {
	ctx := tm.getCtx()
	tabSetKey := tabSetKeyPrefix + nodeID + ":set"

	_, err := g.Redis().Do(ctx, "EVAL", luaScriptRemoveNodeTabs, 2, tabNodeSetKey, tabSetKey, nodeID)
	if err != nil {
		g.Log().Errorf(ctx, "移除节点标签页失败: node_id=%s, error=%v", nodeID, err)
	}
}

// GetTab 根据节点ID和标签页ID获取标签页信息
func (tm *TabManager) GetTab(nodeID string, tabID int) (*entity.Tab, bool) {
	ctx := tm.getCtx()
	tabKey := tabRedisKeyPrefix + nodeID + ":" + strconv.Itoa(tabID)

	val, err := g.Redis().Get(ctx, tabKey)
	if err != nil || val == nil || val.IsEmpty() {
		return nil, false
	}

	valStr := val.String()
	if valStr == "" {
		return nil, false
	}

	var tab entity.Tab
	if err := json.Unmarshal([]byte(valStr), &tab); err != nil {
		g.Log().Errorf(ctx, "反序列化标签页信息失败: node_id=%s, tab_id=%d, error=%v", nodeID, tabID, err)
		return nil, false
	}

	return &tab, true
}

// GetNodeTabs 获取指定节点的所有标签页列表
func (tm *TabManager) GetNodeTabs(nodeID string) []*entity.Tab {
	ctx := tm.getCtx()
	tabSetKey := tabSetKeyPrefix + nodeID + ":set"

	val, err := g.Redis().Do(ctx, "SMEMBERS", tabSetKey)
	if err != nil {
		g.Log().Errorf(ctx, "获取节点标签页ID列表失败: node_id=%s, error=%v", nodeID, err)
		return nil
	}

	if val == nil || val.IsEmpty() {
		return nil
	}

	tabIDStrs := val.Strings()
	tabs := make([]*entity.Tab, 0, len(tabIDStrs))
	for _, tabIDStr := range tabIDStrs {
		tabID, err := strconv.Atoi(tabIDStr)
		if err != nil {
			continue
		}
		if tab, exists := tm.GetTab(nodeID, tabID); exists {
			tabs = append(tabs, tab)
		}
	}

	return tabs
}

// GetAllTabs 获取所有节点的所有标签页列表
func (tm *TabManager) GetAllTabs() []*entity.Tab {
	ctx := tm.getCtx()

	val, err := g.Redis().Do(ctx, "SMEMBERS", tabNodeSetKey)
	if err != nil {
		g.Log().Errorf(ctx, "获取节点ID列表失败: error=%v", err)
		return nil
	}

	if val == nil || val.IsEmpty() {
		return nil
	}

	nodeIDs := val.Strings()
	tabs := make([]*entity.Tab, 0)
	for _, nodeID := range nodeIDs {
		if nodeTabs := tm.GetNodeTabs(nodeID); len(nodeTabs) > 0 {
			tabs = append(tabs, nodeTabs...)
		}
	}

	return tabs
}

// getCtx 获取上下文对象，用于日志记录
func (tm *TabManager) getCtx() context.Context {
	return context.Background()
}
