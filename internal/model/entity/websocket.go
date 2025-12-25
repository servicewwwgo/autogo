// Package entity 定义了WebSocket通信相关的数据实体结构
// 包括通用的WebSocket消息结构、登录请求/响应、心跳请求/响应、错误消息等
// 以及各种业务消息的WebSocket封装结构（标签页、指令、CDP命令等）
package entity

// WSMessage 是WebSocket消息的通用结构
// 所有通过WebSocket传输的消息都遵循这个格式，包含消息类型和数据
type WSMessage struct {
	// Type 是消息类型，用于标识消息的种类（如login、heartbeat、tabs等）
	Type string `json:"type"`
	// Data 是消息的具体数据，类型为any，可以包含任意类型的消息内容
	Data any `json:"data,omitempty"`
}

// HeartbeatRequest 是心跳请求实体
// 客户端定期发送心跳消息以保持WebSocket连接活跃
type HeartbeatRequest struct {
	// Timestamp 是心跳请求的时间戳，用于记录心跳发送的时间
	Timestamp int64 `json:"timestamp"`
}

// HeartbeatResponse 是心跳响应实体
// 服务器响应心跳请求，确认连接仍然活跃
type HeartbeatResponse struct {
	// Success 表示心跳响应是否成功，true表示连接正常
	Success bool `json:"success"`
}

// LoginRequest 是登录请求实体
// 客户端通过WebSocket连接时发送登录请求，提供节点信息进行身份验证
type LoginRequest struct {
	// NodeType 是节点的类型，用于区分不同类型的浏览器节点
	NodeType string `json:"node_type"`
	// NodeID 是节点的唯一标识符
	NodeID string `json:"node_id"`
	// NodeName 是节点的名称，用于人类可读的节点标识
	NodeName string `json:"node_name"`
	// NodeToken 是节点的认证令牌，用于验证节点的身份和权限
	NodeToken string `json:"node_token"`
}

// LoginResponse 是登录响应实体
// 服务器响应登录请求，返回登录是否成功以及相关信息
type LoginResponse struct {
	// Success 表示登录是否成功，true表示登录成功，false表示登录失败
	Success bool `json:"success"`
	// Message 是成功时的消息，当登录成功时包含欢迎信息
	Message string `json:"message,omitempty"`
	// Error 是失败时的错误信息，当登录失败时包含详细的错误描述
	Error string `json:"error,omitempty"`
	// NodeID 是节点ID，登录成功后返回给客户端
	NodeID string `json:"node_id,omitempty"`
}

// ErrorMessage 是错误消息实体
// 用于在WebSocket通信中传输错误信息
type ErrorMessage struct {
	// Error 是错误信息，包含详细的错误描述
	Error string `json:"error"`
	// Message 是错误消息，提供人类可读的错误说明
	Message string `json:"message"`
	// Code 是错误代码，用于程序化处理错误
	Code int `json:"code"`
}

// WSErrorMessage 是WebSocket错误消息结构
// 将ErrorMessage包装成WebSocket消息格式
type WSErrorMessage struct {
	// Type 是消息类型，通常为"error"
	Type string `json:"type"`
	// Data 是错误消息数据，包含ErrorMessage对象
	Data ErrorMessage `json:"data"`
}

// WSLoginRequest 是WebSocket登录请求结构
// 将LoginRequest包装成WebSocket消息格式
type WSLoginRequest struct {
	// Type 是消息类型，通常为"login"
	Type string `json:"type"`
	// Data 是登录请求数据，包含LoginRequest对象
	Data LoginRequest `json:"data"`
}

// WSLoginResponse 是WebSocket登录响应结构
// 将LoginResponse包装成WebSocket消息格式
type WSLoginResponse struct {
	// Type 是消息类型，通常为"login"
	Type string `json:"type"`
	// Data 是登录响应数据，包含LoginResponse对象
	Data LoginResponse `json:"data"`
}

// WSHeartbeatRequest 是WebSocket心跳请求结构
// 将HeartbeatRequest包装成WebSocket消息格式
type WSHeartbeatRequest struct {
	// Type 是消息类型，通常为"heartbeat"
	Type string `json:"type"`
	// Data 是心跳请求数据，包含HeartbeatRequest对象
	Data HeartbeatRequest `json:"data"`
}

// WSHeartbeatResponse 是WebSocket心跳响应结构
// 将HeartbeatResponse包装成WebSocket消息格式
type WSHeartbeatResponse struct {
	// Type 是消息类型，通常为"heartbeat"
	Type string `json:"type"`
	// Data 是心跳响应数据，包含HeartbeatResponse对象
	Data HeartbeatResponse `json:"data"`
}

// WSTabsMessage 是WebSocket标签页消息结构
// 用于在WebSocket连接中传输标签页信息
type WSTabsMessage struct {
	// Type 是消息类型，通常为"tabs"
	Type string `json:"type"`
	// Data 是标签页数据，包含Tab对象
	Data Tab `json:"data"`
}

// WSInstructionsMessage 是WebSocket指令消息结构
// 用于在WebSocket连接中传输指令列表
// 支持多种指令类型，使用 any 类型以保持原始 JSON 格式
type WSInstructionsMessage struct {
	// Type 是消息类型，通常为"instructions"
	Type string `json:"type"`
	// Data 是指令数据，可以是基础 Instruction 数组或具体指令类型数组
	// 使用 any 类型支持多种指令类型：NavigateInstruction, ExecuteScriptInstruction, FindElementInstruction等
	// 客户端可以根据每个指令的 type 字段解析为对应的具体类型
	Data any `json:"data"`
}

// WSInstructionsResponse 是WebSocket指令执行结果消息结构
// 用于在WebSocket连接中传输指令执行结果
type WSInstructionsResponse struct {
	// Type 是消息类型，通常为"instructions"
	Type string `json:"type"`
	// Data 是指令执行结果数据，包含InstructionResults对象
	Data InstructionResults `json:"data"`
}

// WSCDPMessage 是WebSocket CDP命令消息结构
// 用于在WebSocket连接中传输CDP命令
type WSCDPMessage struct {
	// Type 是消息类型，通常为"cdp"
	Type string `json:"type"`
	// Data 是CDP命令数据，包含CDPCommand对象
	Data CDPCommand `json:"data"`
}

// WSCDPResponse 是WebSocket CDP命令执行结果消息结构
// 用于在WebSocket连接中传输CDP命令执行结果
type WSCDPResponse struct {
	// Type 是消息类型，通常为"cdp"
	Type string `json:"type"`
	// Data 是CDP命令执行结果数据，包含CDPResult对象
	Data CDPResult `json:"data"`
}

// WSHTTPMessage 是WebSocket HTTP请求消息结构
// 用于在WebSocket连接中传输HTTP请求命令
type WSHTTPMessage struct {
	// Type 是消息类型，通常为"http"
	Type string `json:"type"`
	// Data 是HTTP请求命令数据，包含HTTPCommand对象
	Data HTTPCommand `json:"data"`
}

// WSHTTPResponse 是WebSocket HTTP请求执行结果消息结构
// 用于在WebSocket连接中传输HTTP请求执行结果
type WSHTTPResponse struct {
	// Type 是消息类型，通常为"http"
	Type string `json:"type"`
	// Data 是HTTP请求执行结果数据，包含HTTPResult对象
	Data HTTPResult `json:"data"`
}