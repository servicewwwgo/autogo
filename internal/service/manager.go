// Package service 提供了全局服务管理功能
// 负责初始化和管理所有管理器实例（节点管理器、标签页管理器、指令结果管理器、CDP结果管理器）和WebSocket服务器
// 提供统一的访问接口，确保整个应用程序中这些服务实例的单例模式
package service

import (
	"context"

	"node/internal/manager"
	"node/internal/websocket"

	"github.com/gogf/gf/v2/frame/g"
)

// 全局服务实例变量，使用单例模式确保整个应用程序中只有一个实例
var (
	// nodeManager 是节点管理器实例，负责管理所有浏览器节点的生命周期和状态
	nodeManager *manager.NodeManager
	// tabManager 是标签页管理器实例，负责管理所有浏览器标签页的创建、删除和状态跟踪
	tabManager *manager.TabManager
	// instructionResultManager 是指令执行结果管理器实例，负责存储和管理指令执行的结果
	instructionResultManager *manager.InstructionResultManager
	// cdpResultManager 是CDP执行结果管理器实例，负责存储和管理Chrome DevTools Protocol命令执行的结果
	cdpResultManager *manager.CDPResultManager
	// httpResultManager 是HTTP执行结果管理器实例，负责存储和管理HTTP请求执行的结果
	httpResultManager *manager.HTTPResultManager
	// wsServer 是WebSocket服务器实例，负责处理WebSocket连接和消息传输
	wsServer *websocket.WebSocketServer
)

// InitManagers 初始化所有管理器和服务实例
// 该函数会创建节点管理器、标签页管理器、指令结果管理器、CDP结果管理器和WebSocket服务器
// 并将管理器实例传递给WebSocket服务器，使其能够访问这些管理器
func InitManagers() {
	ctx := context.Background()
	g.Log().Infof(ctx, "开始初始化所有管理器和服务实例")
	
	nodeManager = manager.NewNodeManager()
	g.Log().Infof(ctx, "节点管理器初始化完成")
	
	tabManager = manager.NewTabManager()
	g.Log().Infof(ctx, "标签页管理器初始化完成")
	
	instructionResultManager = manager.NewInstructionResultManager()
	g.Log().Infof(ctx, "指令结果管理器初始化完成")
	
	cdpResultManager = manager.NewCDPResultManager()
	g.Log().Infof(ctx, "CDP结果管理器初始化完成")
	
	httpResultManager = manager.NewHTTPResultManager()
	g.Log().Infof(ctx, "HTTP结果管理器初始化完成")
	
	wsServer = websocket.NewWebSocketServer(nodeManager, tabManager, instructionResultManager, cdpResultManager, httpResultManager)
	g.Log().Infof(ctx, "WebSocket服务器初始化完成")
	
	g.Log().Infof(ctx, "所有管理器和服务实例初始化完成")
}

// GetNodeManager 获取节点管理器实例
// 返回全局的节点管理器，用于管理浏览器节点的创建、删除和状态查询
func GetNodeManager() *manager.NodeManager {
	return nodeManager
}

// GetTabManager 获取标签页管理器实例
// 返回全局的标签页管理器，用于管理浏览器标签页的创建、删除和状态查询
func GetTabManager() *manager.TabManager {
	return tabManager
}

// GetInstructionResultManager 获取指令执行结果管理器实例
// 返回全局的指令结果管理器，用于存储和查询指令执行的结果
func GetInstructionResultManager() *manager.InstructionResultManager {
	return instructionResultManager
}

// GetCDPResultManager 获取CDP执行结果管理器实例
// 返回全局的CDP结果管理器，用于存储和查询Chrome DevTools Protocol命令执行的结果
func GetCDPResultManager() *manager.CDPResultManager {
	return cdpResultManager
}

// GetHTTPResultManager 获取HTTP执行结果管理器实例
// 返回全局的HTTP结果管理器，用于存储和查询HTTP请求执行的结果
func GetHTTPResultManager() *manager.HTTPResultManager {
	return httpResultManager
}

// GetWebSocketServer 获取WebSocket服务器实例
// 返回全局的WebSocket服务器，用于处理WebSocket连接和消息传输
func GetWebSocketServer() *websocket.WebSocketServer {
	return wsServer
}
