// Package consts 定义了应用程序中使用的所有常量
//
// 业务逻辑：集中管理应用程序中使用的所有常量值，包括WebSocket消息类型、服务路径和API路径等，
// 避免在代码中硬编码字符串，提升代码的可维护性和可读性，便于统一修改和管理。
//
// 实现方式：使用Go语言的const关键字定义常量，按功能分组组织常量定义，
// 使用有意义的常量名称和注释说明每个常量的用途。
//
// 注意事项：
//   - 所有常量值应为小写字符串，保持命名风格一致
//   - 修改常量值会影响整个应用程序的行为，需要谨慎修改
//   - 新增常量时应添加相应的注释说明其用途
//
// 相关代码：
//   - internal/websocket/server.go - 使用消息类型常量处理WebSocket消息
//   - internal/cmd/cmd.go - 使用路径常量注册路由
//   - internal/controller/*/*.go - 使用API路径常量定义路由
package consts

import "context"

// WebSocket消息类型常量，用于标识WebSocket连接中传输的不同类型的消息
//
// 业务逻辑：定义WebSocket通信协议中的消息类型标识符，用于区分不同类型的消息，
// 确保客户端和服务器能够正确解析和处理消息，实现基于消息类型的路由机制。
//
// 实现方式：使用字符串常量定义消息类型，值对应消息类型名称
//
// 注意事项：
//   - 消息类型值必须与客户端保持一致，否则会导致消息解析失败
//   - 新增消息类型时需要同时更新客户端和服务器代码
const (
	// MsgTypeLogin 是登录消息类型，客户端发送此类型消息进行身份验证
	// 相关代码：internal/websocket/server.go - handleLogin() 函数
	MsgTypeLogin = "login"
	// MsgTypeHeartbeat 是心跳消息类型，用于保持WebSocket连接活跃
	// 相关代码：internal/websocket/server.go - handleHeartbeat() 函数
	MsgTypeHeartbeat = "heartbeat"

	// MsgTypeError 是错误消息类型，用于传输错误信息
	// 相关代码：internal/websocket/server.go - 错误消息发送逻辑
	MsgTypeError = "error"
	// MsgTypeInstructions 是指令消息类型，用于传输指令执行相关的信息
	// 相关代码：internal/websocket/server.go - handleInstructions() 函数
	MsgTypeInstructions = "instructions"
	// MsgTypeCDP 是CDP命令消息类型，用于传输Chrome DevTools Protocol命令相关信息
	// 相关代码：internal/websocket/server.go - handleCDP() 函数
	MsgTypeCDP = "cdp"
	// MsgTypeHTTP 是HTTP请求消息类型，用于传输HTTP请求相关信息
	// 相关代码：internal/websocket/server.go - handleHTTP() 函数
	MsgTypeHTTP = "http"
	// MsgTypeLog 是日志消息类型，客户端发送此类型消息传输日志信息
	// 相关代码：internal/websocket/server.go - handleLogMessage() 函数
	MsgTypeLog = "log"
	// MsgTypeLogger 是Logger控制消息类型，服务器发送此类型消息控制客户端的Logger开关
	// 相关代码：internal/websocket/server.go - handleLoggerMessage() 函数
	MsgTypeLogger = "logger"
)

// WebSocket路径常量，定义了WebSocket服务的访问路径
//
// 业务逻辑：定义WebSocket服务的统一访问路径，客户端通过此路径建立WebSocket连接，
// 确保客户端和服务器使用相同的路径，避免路径不一致导致的连接失败。
//
// 实现方式：使用字符串常量定义路径值
//
// 注意事项：
//   - 路径值必须以"/"开头，符合HTTP路径规范
//   - 修改路径值需要同时更新客户端连接代码
const (
	// WebSocketPath 是WebSocket服务的根路径，客户端通过此路径建立WebSocket连接
	// 相关代码：internal/cmd/cmd.go - 注册WebSocket路由
	WebSocketPath = "/ws"
)

// HTTP API路径常量，定义了所有HTTP API接口的访问路径
//
// 业务逻辑：定义所有HTTP API接口的统一访问路径，确保API路径的一致性和可维护性，
// 便于API版本管理和路由配置，避免路径硬编码导致的维护困难。
//
// 实现方式：使用字符串常量定义API路径，按功能模块组织
//
// 注意事项：
//   - 所有API路径应以"/api/"开头，遵循RESTful API设计规范
//   - 路径值必须与路由注册时的路径保持一致
//   - 修改路径值需要同时更新路由注册代码和API文档
const (
	// APIPathNodeList 是节点列表API的路径，用于获取所有节点的列表
	// 相关代码：internal/controller/node/node.go - 节点列表接口
	APIPathNodeList = "/api/node/list"
	// APIPathTabList 是标签页列表API的路径，用于获取所有标签页的列表
	// 相关代码：internal/controller/node/node.go - 标签页列表接口
	APIPathTabList = "/api/tab/list"
	// APIPathInstruction 是指令API的路径，用于执行和管理指令
	// 相关代码：internal/controller/instruction/instruction.go - 指令执行接口
	APIPathInstruction = "/api/instruction"
	// APIPathCDP 是CDP命令API的路径，用于执行Chrome DevTools Protocol命令
	// 相关代码：internal/controller/cdp/cdp.go - CDP命令执行接口
	APIPathCDP = "/api/cdp"
	// APIPathHTTP 是HTTP请求API的路径，用于执行HTTP请求
	// 相关代码：internal/controller/http/http.go - HTTP请求执行接口
	APIPathHTTP = "/api/http"
	// APIPathLog 是日志API的路径，用于查询和管理节点日志
	// 相关代码：internal/controller/log/log.go - 日志查询接口
	APIPathLog = "/api/log"
)

// Context key类型，用于在context中存储值
//
// 业务逻辑：定义类型化的context key，用于在context中安全地存储和获取值，
// 避免使用字符串key导致的key冲突问题，提供类型安全的context值访问机制。
//
// 实现方式：使用自定义类型作为context key，通过类型断言获取值
//
// 注意事项：
//   - context key应该是未导出的类型，避免外部包直接访问
//   - 使用类型化的key可以避免不同包之间的key冲突
type ctxKey string

const (
	// CtxKeySessionID 是context中存储会话ID的key
	// 相关代码：internal/websocket/server.go - handleLoginMessage() 函数存储sessionID
	CtxKeySessionID ctxKey = "session_id"
)

// GetSessionIDFromCtx 从context中获取会话ID
//
// 业务逻辑：从context中提取存储的会话ID，供其他模块使用，实现会话信息的传递和共享。
//
// 实现方式：使用context.Value方法获取存储的值，并进行类型断言转换为字符串
//
// 注意事项：
//   - 如果context中不存在sessionID，返回空字符串
//   - 类型断言失败时返回空字符串，不会panic
//
// 相关代码：
//   - internal/websocket/server.go - handleLoginMessage() 函数存储sessionID
//
// Args:
//   - ctx: 上下文对象，可能包含sessionID
//
// Returns:
//   - sessionID: 会话ID字符串，如果不存在则返回空字符串
func GetSessionIDFromCtx(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if sessionID, ok := ctx.Value(CtxKeySessionID).(string); ok {
		return sessionID
	}
	return ""
}
