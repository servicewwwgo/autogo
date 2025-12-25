// Package consts 定义了应用程序中使用的所有常量
// 包括WebSocket消息类型、WebSocket路径和HTTP API路径等常量定义
package consts

// WebSocket消息类型常量，用于标识WebSocket连接中传输的不同类型的消息
const (
	// MsgTypeLogin 是登录消息类型，客户端发送此类型消息进行身份验证
	MsgTypeLogin = "login"
	// MsgTypeHeartbeat 是心跳消息类型，用于保持WebSocket连接活跃
	MsgTypeHeartbeat = "heartbeat"
	// MsgTypeTabs 是标签页消息类型，用于传输标签页相关的信息
	MsgTypeTabs = "tabs"
	// MsgTypeError 是错误消息类型，用于传输错误信息
	MsgTypeError = "error"
	// MsgTypeInstructions 是指令消息类型，用于传输指令执行相关的信息
	MsgTypeInstructions = "instructions"
	// MsgTypeCDP 是CDP命令消息类型，用于传输Chrome DevTools Protocol命令相关信息
	MsgTypeCDP = "cdp"
	// MsgTypeHttp 是HTTP请求消息类型，用于传输HTTP请求相关信息
	MsgTypeHttp = "http"
)

// WebSocket路径常量，定义了WebSocket服务的访问路径
const (
	// WebSocketPath 是WebSocket服务的根路径，客户端通过此路径建立WebSocket连接
	WebSocketPath = "/ws"
)

// HTTP API路径常量，定义了所有HTTP API接口的访问路径
const (
	// APIPathNodeList 是节点列表API的路径，用于获取所有节点的列表
	APIPathNodeList = "/api/node/list"
	// APIPathTabList 是标签页列表API的路径，用于获取所有标签页的列表
	APIPathTabList = "/api/tab/list"
	// APIPathInstruction 是指令API的路径，用于执行和管理指令
	APIPathInstruction = "/api/instruction"
	// APIPathCDP 是CDP命令API的路径，用于执行Chrome DevTools Protocol命令
	APIPathCDP = "/api/cdp"
	// APIPathHttp 是HTTP请求API的路径，用于执行HTTP请求
	APIPathHttp = "/api/http"
)
