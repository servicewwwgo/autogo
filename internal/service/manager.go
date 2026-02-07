// Package service 提供了全局服务管理功能
//
// 业务逻辑：统一管理应用程序的核心服务组件（节点管理器、结果管理器、WebSocket服务器），
// 确保这些关键服务在整个应用生命周期中保持单例模式，避免重复创建和资源浪费。
//
// 实现方式：使用包级变量存储全局服务实例，通过 InitManagers() 函数统一初始化，
// 通过 Get*() 函数提供统一的访问接口，确保服务实例的唯一性和可访问性。
//
// 注意事项：
//   - InitManagers() 必须在应用启动时调用，且只能调用一次
//   - 所有 Get*() 函数在 InitManagers() 调用前返回 nil，调用方需要检查返回值
//   - 服务实例的生命周期与应用程序一致，不支持动态重新初始化
//
// 相关代码：
//   - internal/cmd/cmd.go - 应用启动时调用 InitManagers()
//   - internal/logic/*/*.go - 各业务逻辑层通过 Get*() 函数获取服务实例
//   - internal/websocket/server.go - WebSocketServer 依赖所有管理器实例
package service

import (
	"context"

	"autogo/internal/manager"
	"autogo/internal/websocket"

	"github.com/gogf/gf/v2/frame/g"
)

// 全局服务实例变量，使用单例模式确保整个应用程序中只有一个实例
//
// 业务逻辑：集中存储应用程序的核心服务组件，避免在多个模块中重复创建相同的服务实例，
// 确保服务状态的一致性和资源的有效利用。
//
// 实现方式：使用包级私有变量存储服务实例，通过 InitManagers() 初始化，通过 Get*() 函数对外暴露。
//
// 注意事项：
//   - 这些变量在 InitManagers() 调用前为 nil，调用后才会被初始化
//   - 变量为包级私有，外部只能通过 Get*() 函数访问，保证访问的安全性
//   - 不支持并发初始化，InitManagers() 应在应用启动阶段单线程调用
var (
	// nodeManager 是节点管理器实例，负责管理所有浏览器节点的生命周期和状态
	// 相关代码：internal/manager/node_manager.go
	nodeManager *manager.NodeManager
	// instructionResultManager 是指令执行结果管理器实例，负责存储和管理指令执行的结果
	// 相关代码：internal/manager/instruction_result_manager.go
	instructionResultManager *manager.InstructionResultManager
	// cdpResultManager 是CDP执行结果管理器实例，负责存储和管理Chrome DevTools Protocol命令执行的结果
	// 相关代码：internal/manager/cdp_result_manager.go
	cdpResultManager *manager.CDPResultManager
	// httpResultManager 是HTTP执行结果管理器实例，负责存储和管理HTTP请求执行的结果
	// 相关代码：internal/manager/http_result_manager.go
	httpResultManager *manager.HttpResultManager
	// logResultManager 是日志结果管理器实例，负责存储和管理节点的日志信息
	// 相关代码：internal/manager/log_result_manager.go
	logResultManager *manager.LogResultManager
	// wsServer 是WebSocket服务器实例，负责处理WebSocket连接和消息传输
	// 相关代码：internal/websocket/server.go
	wsServer *websocket.WebSocketServer
)

// InitManagers 初始化所有管理器和服务实例
//
// 业务逻辑：在应用启动时统一初始化所有核心服务组件，建立服务之间的依赖关系，
// 确保 WebSocket 服务器能够访问所有管理器，实现完整的服务功能。
//
// 实现方式：按顺序创建各个管理器实例（节点管理器、指令结果管理器、CDP结果管理器、HTTP结果管理器），
// 最后创建 WebSocket 服务器并注入所有管理器依赖，使用 GoFrame 日志记录初始化过程。
//
// 注意事项：
//   - 该函数应在应用启动时调用一次，重复调用会导致服务实例被覆盖
//   - 初始化顺序很重要：必须先初始化管理器，再初始化依赖管理器的 WebSocket 服务器
//   - 初始化失败不会返回错误，但会记录日志，调用方应检查日志确认初始化成功
//   - 使用 context.Background() 创建上下文，适合应用启动阶段的初始化操作
//
// 相关代码：
//   - internal/cmd/cmd.go - 应用启动入口，调用此函数
//   - internal/manager/*.go - 各管理器的构造函数
//   - internal/websocket/server.go - NewWebSocketServer() 函数接收管理器依赖
func InitManagers() {
	ctx := context.Background()
	g.Log().Infof(ctx, "开始初始化所有管理器和服务实例")

	nodeManager = manager.NewNodeManager(ctx)
	g.Log().Infof(ctx, "节点管理器初始化完成")

	instructionResultManager = manager.NewInstructionResultManager()
	g.Log().Infof(ctx, "指令结果管理器初始化完成")

	cdpResultManager = manager.NewCDPResultManager()
	g.Log().Infof(ctx, "CDP结果管理器初始化完成")

	httpResultManager = manager.NewHttpResultManager()
	g.Log().Infof(ctx, "HTTP结果管理器初始化完成")

	logResultManager = manager.NewLogResultManager(ctx)
	g.Log().Infof(ctx, "日志结果管理器初始化完成")

	wsServer = websocket.NewWebSocketServer(nodeManager, instructionResultManager, cdpResultManager, httpResultManager, logResultManager)
	g.Log().Infof(ctx, "WebSocket服务器初始化完成")

	g.Log().Infof(ctx, "所有管理器和服务实例初始化完成")
}

// GetNodeManager 获取节点管理器实例
//
// 业务逻辑：提供统一的节点管理器访问接口，供业务逻辑层管理浏览器节点的生命周期和状态。
//
// 实现方式：直接返回包级变量 nodeManager，如果未初始化则返回 nil。
//
// 注意事项：
//   - 返回值可能为 nil（在 InitManagers() 调用前），调用方应检查返回值
//   - 返回的是全局单例实例，所有调用者共享同一个实例
//
// 相关代码：
//   - internal/logic/node/node.go - 节点相关的业务逻辑
//   - internal/logic/instruction/instruction.go - 指令执行需要查询节点信息
//   - internal/logic/cdp/cdp.go - CDP 命令执行需要节点信息
func GetNodeManager() *manager.NodeManager {
	return nodeManager
}

// GetInstructionResultManager 获取指令执行结果管理器实例
//
// 业务逻辑：提供统一的指令结果管理器访问接口，供业务逻辑层存储和查询指令执行的结果。
//
// 实现方式：直接返回包级变量 instructionResultManager，如果未初始化则返回 nil。
//
// 注意事项：
//   - 返回值可能为 nil（在 InitManagers() 调用前），调用方应检查返回值
//   - 返回的是全局单例实例，所有调用者共享同一个实例
//   - 管理器使用内存存储，应用重启后数据会丢失
//
// 相关代码：
//   - internal/logic/instruction/instruction.go - 指令执行和结果存储
//   - internal/websocket/server.go - WebSocket 服务器接收指令执行结果
func GetInstructionResultManager() *manager.InstructionResultManager {
	return instructionResultManager
}

// GetCDPResultManager 获取CDP执行结果管理器实例
//
// 业务逻辑：提供统一的CDP结果管理器访问接口，供业务逻辑层存储和查询Chrome DevTools Protocol命令执行的结果。
//
// 实现方式：直接返回包级变量 cdpResultManager，如果未初始化则返回 nil。
//
// 注意事项：
//   - 返回值可能为 nil（在 InitManagers() 调用前），调用方应检查返回值
//   - 返回的是全局单例实例，所有调用者共享同一个实例
//   - 管理器使用通道机制实现异步结果通知，支持超时等待
//   - 结果数据存储在内存中，使用 TTL 自动管理过期（默认15分钟）
//
// 相关代码：
//   - internal/logic/cdp/cdp.go - CDP 命令执行和结果存储
//   - internal/websocket/server.go - WebSocket 服务器接收 CDP 执行结果
func GetCDPResultManager() *manager.CDPResultManager {
	return cdpResultManager
}

// GetHttpResultManager 获取HTTP执行结果管理器实例
//
// 业务逻辑：提供统一的HTTP结果管理器访问接口，供业务逻辑层存储和管理HTTP请求执行的结果。
//
// 实现方式：直接返回包级变量 httpResultManager，如果未初始化则返回 nil。
//
// 注意事项：
//   - 返回值可能为 nil（在 InitManagers() 调用前），调用方应检查返回值
//   - 返回的是全局单例实例，所有调用者共享同一个实例
//   - 管理器使用通道机制实现异步结果通知，支持超时等待
//   - 结果数据存储在内存中，使用 TTL 自动管理过期
//
// 相关代码：
//   - internal/logic/http/http.go - HTTP 请求执行和结果存储
//   - internal/websocket/server.go - WebSocket 服务器接收 HTTP 执行结果
func GetHttpResultManager() *manager.HttpResultManager {
	return httpResultManager
}

// GetLogResultManager 获取日志结果管理器实例
//
// 业务逻辑：提供统一的日志结果管理器访问接口，供业务逻辑层存储和查询节点的日志信息。
//
// 实现方式：直接返回包级变量 logResultManager，如果未初始化则返回 nil。
//
// 注意事项：
//   - 返回值可能为 nil（在 InitManagers() 调用前），调用方应检查返回值
//   - 返回的是全局单例实例，所有调用者共享同一个实例
//   - 管理器使用内存存储，应用重启后数据会丢失
//   - 日志数据通过TTL自动管理过期（默认30分钟）
//
// 相关代码：
//   - internal/logic/log/log.go - 日志查询和管理逻辑
//   - internal/websocket/server.go - WebSocket 服务器接收日志消息
func GetLogResultManager() *manager.LogResultManager {
	return logResultManager
}

// GetWebSocketServer 获取WebSocket服务器实例
//
// 业务逻辑：提供统一的WebSocket服务器访问接口，供业务逻辑层处理浏览器节点的WebSocket连接和消息传输。
//
// 实现方式：直接返回包级变量 wsServer，如果未初始化则返回 nil。
//
// 注意事项：
//   - 返回值可能为 nil（在 InitManagers() 调用前），调用方应检查返回值
//   - 返回的是全局单例实例，所有调用者共享同一个实例
//   - WebSocket 服务器依赖所有管理器实例，确保 InitManagers() 已正确调用
//   - 服务器负责处理节点连接、标签页同步、指令和CDP命令的传输
//
// 相关代码：
//   - internal/cmd/cmd.go - 应用启动时注册 WebSocket 路由
//   - internal/logic/instruction/instruction.go - 通过 WebSocket 发送指令
//   - internal/logic/cdp/cdp.go - 通过 WebSocket 发送 CDP 命令
//   - internal/logic/http/http.go - 通过 WebSocket 发送 HTTP 请求
func GetWebSocketServer() *websocket.WebSocketServer {
	return wsServer
}
