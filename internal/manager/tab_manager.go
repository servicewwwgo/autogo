// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
// 所有管理器都使用读写锁保证并发安全，支持多协程并发访问
package manager

import (
	"context"
	"sync"

	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// TabManager 是标签页管理器，负责管理所有浏览器标签页的状态信息
// 提供标签页的添加、删除、查询等功能，使用读写锁保证并发安全
// 标签页管理器使用两级映射表结构：第一层以节点ID为键，第二层以标签页ID为键
type TabManager struct {
	// tabs 是标签页映射表，采用两级映射结构
	// 第一层key为node_id（节点ID），第二层key为tab_id（标签页ID），value为标签页实体对象
	// 这种结构便于按节点组织标签页，快速查找特定节点的所有标签页
	tabs map[string]map[int]*entity.Tab
	// mu 是读写锁，用于保证并发访问时的线程安全
	// 读操作使用RLock，写操作使用Lock
	mu sync.RWMutex
}

// NewTabManager 创建并返回一个新的标签页管理器实例
// 初始化空的标签页映射表，返回的实例可以立即使用
func NewTabManager() *TabManager {
	return &TabManager{
		tabs: make(map[string]map[int]*entity.Tab),
	}
}

// AddTab 添加或更新标签页信息
// 如果标签页已存在，则更新标签页信息；如果不存在，则添加新标签页
// 如果节点不存在，会自动创建节点的标签页映射
// nodeID: 节点ID，标识标签页所属的节点
// tab: 包含标签页信息的实体对象（标签页ID、索引、URL等）
func (tm *TabManager) AddTab(nodeID string, tab *entity.Tab) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.tabs[nodeID] == nil {
		tm.tabs[nodeID] = make(map[int]*entity.Tab)
	}

	tm.tabs[nodeID][tab.TabID] = tab
	g.Log().Infof(tm.getCtx(), "标签页已添加/更新: node_id=%s, tab_id=%d, url=%s", nodeID, tab.TabID, tab.URL)
}

// RemoveTab 移除指定节点的指定标签页
// 如果标签页存在则删除，如果删除后节点下没有标签页了，则同时删除节点映射
// nodeID: 节点ID，标识标签页所属的节点
// tabID: 要移除的标签页ID
func (tm *TabManager) RemoveTab(nodeID string, tabID int) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if nodeTabs, exists := tm.tabs[nodeID]; exists {
		if tab, tabExists := nodeTabs[tabID]; tabExists {
			delete(nodeTabs, tabID)
			g.Log().Infof(tm.getCtx(), "标签页已移除: node_id=%s, tab_id=%d, url=%s", nodeID, tabID, tab.URL)

			// 如果节点下没有标签页了，删除节点映射，避免内存泄漏
			if len(nodeTabs) == 0 {
				delete(tm.tabs, nodeID)
				g.Log().Infof(tm.getCtx(), "节点映射已删除（无标签页）: node_id=%s", nodeID)
			}
		} else {
			g.Log().Infof(tm.getCtx(), "移除标签页失败，标签页不存在: node_id=%s, tab_id=%d", nodeID, tabID)
		}
	} else {
		g.Log().Infof(tm.getCtx(), "移除标签页失败，节点不存在: node_id=%s, tab_id=%d", nodeID, tabID)
	}
}

// RemoveNode 移除指定节点的所有标签页
// 当节点断开连接时调用此方法，清理该节点下的所有标签页
// nodeID: 要移除的节点ID
func (tm *TabManager) RemoveNode(nodeID string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if nodeTabs, exists := tm.tabs[nodeID]; exists {
		tabCount := len(nodeTabs)
		for tabID := range nodeTabs {
			delete(nodeTabs, tabID)
		}
		delete(tm.tabs, nodeID)
		g.Log().Infof(tm.getCtx(), "节点所有标签页已移除: node_id=%s, removed_tab_count=%d", nodeID, tabCount)
	} else {
		g.Log().Infof(tm.getCtx(), "移除节点标签页失败，节点不存在: node_id=%s", nodeID)
	}
}

// GetTab 根据节点ID和标签页ID获取标签页信息
// 返回标签页实体对象和是否存在标志
// nodeID: 节点ID，标识标签页所属的节点
// tabID: 要查询的标签页ID
// 返回值: 第一个是标签页实体对象（如果存在），第二个是是否存在标志（true表示存在，false表示不存在）
func (tm *TabManager) GetTab(nodeID string, tabID int) (*entity.Tab, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	if nodeTabs, exists := tm.tabs[nodeID]; exists {
		tab, tabExists := nodeTabs[tabID]
		if tabExists {
			g.Log().Infof(tm.getCtx(), "获取标签页信息成功: node_id=%s, tab_id=%d, url=%s", nodeID, tabID, tab.URL)
		} else {
			g.Log().Infof(tm.getCtx(), "标签页不存在: node_id=%s, tab_id=%d", nodeID, tabID)
		}
		return tab, tabExists
	}
	g.Log().Infof(tm.getCtx(), "节点不存在或没有标签页: node_id=%s, tab_id=%d", nodeID, tabID)
	return nil, false
}

// GetNodeTabs 获取指定节点的所有标签页列表
// 返回该节点下所有标签页的切片，如果节点不存在或没有标签页则返回空切片
// nodeID: 节点ID，要查询的节点
// 返回值: 包含该节点所有标签页实体的切片
func (tm *TabManager) GetNodeTabs(nodeID string) []*entity.Tab {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	if nodeTabs, exists := tm.tabs[nodeID]; exists {
		tabs := make([]*entity.Tab, 0, len(nodeTabs))
		for _, tab := range nodeTabs {
			tabs = append(tabs, tab)
		}
		g.Log().Infof(tm.getCtx(), "获取节点标签页列表成功: node_id=%s, tab_count=%d", nodeID, len(tabs))
		return tabs
	}
	g.Log().Infof(tm.getCtx(), "节点不存在或没有标签页: node_id=%s", nodeID)
	return []*entity.Tab{}
}

// GetAllTabs 获取所有节点的所有标签页列表
// 遍历所有节点，收集所有标签页，返回一个包含所有标签页的切片
// 返回值: 包含所有标签页实体的切片
func (tm *TabManager) GetAllTabs() []*entity.Tab {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	tabs := make([]*entity.Tab, 0)
	nodeCount := 0
	for _, nodeTabs := range tm.tabs {
		nodeCount++
		for _, tab := range nodeTabs {
			tabs = append(tabs, tab)
		}
	}
	g.Log().Infof(tm.getCtx(), "获取所有标签页列表成功: node_count=%d, total_tab_count=%d", nodeCount, len(tabs))
	return tabs
}

// getCtx 获取上下文对象，用于日志记录
// 返回一个后台上下文，供日志记录函数使用
func (tm *TabManager) getCtx() context.Context {
	return context.Background()
}
