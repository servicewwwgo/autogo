// Package entity 定义了WebSocket通信相关的数据实体结构
// 包括通用的WebSocket消息结构、登录请求/响应、心跳请求/响应、错误消息等
// 以及各种业务消息的WebSocket封装结构（标签页、指令、CDP命令等）
package entity

// WSMessage 是WebSocket消息的通用结构
//
// 业务逻辑：定义WebSocket通信的统一消息格式，用于在服务器和浏览器节点之间传输各种类型的消息，
// 支持消息类型路由，实现不同类型消息的统一处理和分发，简化WebSocket消息的解析和处理逻辑。
//
// 实现方式：使用结构体定义消息类型和数据字段，通过JSON序列化传输，
// Type字段用于标识消息种类，Data字段使用any类型支持任意类型的消息内容，使用omitempty标签。
//
// 注意事项：
//   - Type字段必须与consts包中定义的消息类型常量匹配（如MsgTypeLogin、MsgTypeHeartbeat等）
//   - Data字段类型为any，需要根据Type字段进行类型断言或JSON反序列化
//   - 所有WebSocket消息都遵循此格式，包括登录、心跳、指令、CDP命令、HTTP请求等
//   - 消息解析失败时应该记录错误日志，避免因格式错误导致连接断开
//
// 相关代码：
//   - internal/websocket/server.go - handleMessage() 函数根据Type字段路由消息
//   - internal/consts/consts.go - 定义消息类型常量（MsgTypeLogin、MsgTypeHeartbeat等）
type WSMessage struct {
	// Type 是消息类型，用于标识消息的种类（如login、heartbeat、tabs等）
	Type string `json:"type"`
	// Data 是消息的具体数据，类型为any，可以包含任意类型的消息内容
	Data any `json:"data,omitempty"`
}

// HeartbeatRequest 是心跳请求实体
//
// 业务逻辑：客户端定期发送心跳消息以保持WebSocket连接活跃，防止连接因超时被关闭，
// 同时用于检测连接状态，确保服务器和客户端之间的通信链路正常。
//
// 实现方式：使用结构体定义时间戳字段，通过JSON序列化传输，
// Timestamp字段记录心跳发送的时间，可用于计算网络延迟和连接质量。
//
// 注意事项：
//   - 心跳间隔建议设置为30秒，避免过于频繁或过于稀疏
//   - Timestamp字段使用Unix时间戳（秒或毫秒），需要与服务器时间同步
//   - 服务器收到心跳后会更新节点的TTL，延长节点在线状态
//   - 心跳超时未收到会导致连接被关闭，节点状态被清理
//
// 相关代码：
//   - internal/websocket/server.go - handleHeartbeatMessage() 函数处理心跳请求
//   - internal/manager/node_manager.go - UpdateNodeTTL() 函数更新节点TTL
type HeartbeatRequest struct {
	// Timestamp 是心跳请求的时间戳，用于记录心跳发送的时间
	Timestamp int64 `json:"timestamp"`
}

// HeartbeatResponse 是心跳响应实体
//
// 业务逻辑：服务器响应心跳请求，确认连接仍然活跃，同时通知客户端服务器正常运行，
// 实现双向心跳检测，确保客户端和服务器都能感知到对方的连接状态。
//
// 实现方式：使用结构体定义成功标志字段，通过JSON序列化传输，
// Success字段标识心跳响应是否成功，通常为true表示连接正常。
//
// 注意事项：
//   - Success字段通常为true，只有在服务器异常时才会返回false
//   - 客户端收到心跳响应后可以确认连接正常，继续发送业务消息
//   - 如果长时间未收到心跳响应，客户端应该尝试重连
//
// 相关代码：
//   - internal/websocket/server.go - handleHeartbeatMessage() 函数发送心跳响应
type HeartbeatResponse struct {
	// Success 表示心跳响应是否成功，true表示连接正常
	Success bool `json:"success"`
}

// LoginRequest 是登录请求实体
//
// 业务逻辑：客户端通过WebSocket连接时发送登录请求，提供节点信息进行身份验证，
// 实现节点的身份识别和权限验证，确保只有授权的浏览器节点可以连接到服务器。
//
// 实现方式：使用结构体定义节点类型、ID、名称和认证令牌，通过JSON序列化传输，
// 服务器验证NodeToken后注册节点，返回登录结果。
//
// 注意事项：
//   - NodeToken必须与服务器配置的令牌匹配，否则登录会失败
//   - NodeID必须全局唯一，如果已存在相同ID的节点，新节点会覆盖旧节点
//   - NodeName用于人类可读的节点标识，支持通过名称查询节点
//   - NodeType用于区分不同类型的浏览器节点，可用于节点筛选和统计
//   - 登录成功后节点会被注册到NodeManager，开始接收业务消息
//
// 相关代码：
//   - internal/websocket/server.go - handleLoginMessage() 函数处理登录请求
//   - internal/middleware/jwt_auth.go - 验证NodeToken的有效性
//   - internal/manager/node_manager.go - AddNode() 函数注册节点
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
//
// 业务逻辑：服务器响应登录请求，返回登录是否成功以及相关信息，
// 通知客户端登录结果，成功时返回节点ID和欢迎消息，失败时返回错误信息。
//
// 实现方式：使用结构体定义成功标志、消息、错误信息和节点ID，通过JSON序列化传输，
// Success字段标识登录是否成功，Message和Error字段使用omitempty标签。
//
// 注意事项：
//   - Success为true时，Message字段包含欢迎信息，NodeID字段返回节点ID
//   - Success为false时，Error字段包含详细的错误描述（如令牌无效、节点ID冲突等）
//   - 客户端收到登录响应后，成功则开始发送心跳和业务消息，失败则关闭连接
//
// 相关代码：
//   - internal/websocket/server.go - handleLoginMessage() 函数发送登录响应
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
//
// 业务逻辑：用于在WebSocket通信中传输错误信息，提供统一的错误处理机制，
// 支持错误代码和错误消息的分离，便于客户端进行程序化错误处理和用户友好的错误提示。
//
// 实现方式：使用结构体定义错误信息、错误消息和错误代码，通过JSON序列化传输，
// Error字段包含详细的错误描述，Message字段提供人类可读的错误说明，Code字段用于程序化处理。
//
// 注意事项：
//   - Error字段包含技术性的错误描述，用于日志记录和调试
//   - Message字段提供用户友好的错误说明，用于前端展示
//   - Code字段用于程序化错误处理，不同的错误代码对应不同的处理逻辑
//   - 错误消息可以通过WSErrorMessage包装成WebSocket消息格式发送
//
// 相关代码：
//   - internal/websocket/server.go - handleErrorMessage() 函数处理错误消息
//   - internal/websocket/server.go - 各种错误场景下发送ErrorMessage
type ErrorMessage struct {
	// Error 是错误信息，包含详细的错误描述
	Error string `json:"error"`
	// Message 是错误消息，提供人类可读的错误说明
	Message string `json:"message"`
	// Code 是错误代码，用于程序化处理错误
	Code int `json:"code"`
}

// WSErrorMessage 是WebSocket错误消息结构
//
// 业务逻辑：将ErrorMessage包装成WebSocket消息格式，用于在WebSocket连接中传输错误信息，
// 实现统一的错误消息格式，支持错误消息的类型路由和处理。
//
// 实现方式：使用结构体定义消息类型和错误数据，通过JSON序列化传输，
// Type字段固定为"error"，Data字段包含ErrorMessage对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeError，用于消息类型路由
//   - Data字段包含完整的错误信息，包括错误描述、错误消息和错误代码
//   - 错误消息可以通过WebSocket发送给客户端，用于错误通知和日志记录
//
// 相关代码：
//   - internal/websocket/server.go - handleErrorMessage() 函数处理错误消息
type WSErrorMessage struct {
	// Type 是消息类型，通常为"error"
	Type string `json:"type"`
	// Data 是错误消息数据，包含ErrorMessage对象
	Data ErrorMessage `json:"data"`
}

// WSLoginRequest 是WebSocket登录请求结构
//
// 业务逻辑：将LoginRequest包装成WebSocket消息格式，用于在WebSocket连接中传输登录请求，
// 实现节点身份验证和注册，确保只有授权的浏览器节点可以连接到服务器。
//
// 实现方式：使用结构体定义消息类型和登录请求数据，通过JSON序列化传输，
// Type字段固定为"login"，Data字段包含LoginRequest对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeLogin，用于消息类型路由
//   - Data字段包含完整的节点信息，包括节点类型、ID、名称和认证令牌
//   - 登录请求是WebSocket连接建立后的第一条消息，必须在发送其他消息之前完成
//
// 相关代码：
//   - internal/websocket/server.go - handleLoginMessage() 函数处理登录请求
type WSLoginRequest struct {
	// Type 是消息类型，通常为"login"
	Type string `json:"type"`
	// Data 是登录请求数据，包含LoginRequest对象
	Data LoginRequest `json:"data"`
}

// WSLoginResponse 是WebSocket登录响应结构
//
// 业务逻辑：将LoginResponse包装成WebSocket消息格式，用于在WebSocket连接中传输登录响应，
// 通知客户端登录结果，成功时返回节点ID和欢迎消息，失败时返回错误信息。
//
// 实现方式：使用结构体定义消息类型和登录响应数据，通过JSON序列化传输，
// Type字段固定为"login"，Data字段包含LoginResponse对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeLogin，用于消息类型路由
//   - Data字段包含登录结果，包括成功标志、消息、错误信息和节点ID
//   - 登录响应是服务器对登录请求的回复，客户端收到后根据结果决定后续操作
//
// 相关代码：
//   - internal/websocket/server.go - handleLoginMessage() 函数发送登录响应
type WSLoginResponse struct {
	// Type 是消息类型，通常为"login"
	Type string `json:"type"`
	// Data 是登录响应数据，包含LoginResponse对象
	Data LoginResponse `json:"data"`
}

// WSHeartbeatRequest 是WebSocket心跳请求结构
//
// 业务逻辑：将HeartbeatRequest包装成WebSocket消息格式，用于在WebSocket连接中传输心跳请求，
// 保持连接活跃，防止连接因超时被关闭，同时用于检测连接状态。
//
// 实现方式：使用结构体定义消息类型和心跳请求数据，通过JSON序列化传输，
// Type字段固定为"heartbeat"，Data字段包含HeartbeatRequest对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeHeartbeat，用于消息类型路由
//   - Data字段包含心跳时间戳，用于记录心跳发送时间
//   - 心跳请求应该定期发送（建议30秒间隔），确保连接保持活跃
//
// 相关代码：
//   - internal/websocket/server.go - handleHeartbeatMessage() 函数处理心跳请求
type WSHeartbeatRequest struct {
	// Type 是消息类型，通常为"heartbeat"
	Type string `json:"type"`
	// Data 是心跳请求数据，包含HeartbeatRequest对象
	Data HeartbeatRequest `json:"data"`
}

// WSHeartbeatResponse 是WebSocket心跳响应结构
//
// 业务逻辑：将HeartbeatResponse包装成WebSocket消息格式，用于在WebSocket连接中传输心跳响应，
// 确认连接仍然活跃，通知客户端服务器正常运行，实现双向心跳检测。
//
// 实现方式：使用结构体定义消息类型和心跳响应数据，通过JSON序列化传输，
// Type字段固定为"heartbeat"，Data字段包含HeartbeatResponse对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeHeartbeat，用于消息类型路由
//   - Data字段包含心跳响应结果，Success字段通常为true表示连接正常
//   - 心跳响应是服务器对心跳请求的回复，客户端收到后可以确认连接正常
//
// 相关代码：
//   - internal/websocket/server.go - handleHeartbeatMessage() 函数发送心跳响应
type WSHeartbeatResponse struct {
	// Type 是消息类型，通常为"heartbeat"
	Type string `json:"type"`
	// Data 是心跳响应数据，包含HeartbeatResponse对象
	Data HeartbeatResponse `json:"data"`
}

// WSInstructionsMessage 是WebSocket指令消息结构
//
// 业务逻辑：用于在WebSocket连接中传输指令列表，支持批量发送多个指令到浏览器节点执行，
// 实现浏览器自动化操作的远程控制，支持多种指令类型的统一传输格式。
//
// 实现方式：使用结构体定义消息类型和指令数据，通过JSON序列化传输，
// Type字段固定为"instructions"，Data字段使用any类型支持多种指令类型数组。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeInstructions，用于消息类型路由
//   - Data字段可以是基础Instruction数组或具体指令类型数组（NavigateInstruction、ExecuteScriptInstruction等）
//   - 使用any类型保持原始JSON格式，客户端可以根据每个指令的type字段解析为对应的具体类型
//   - 指令数组中的指令会按顺序执行，支持指令级别的延迟、重试、超时等控制
//
// 相关代码：
//   - internal/logic/instruction/instruction.go - Instruction() 函数构建并发送WSInstructionsMessage
//   - internal/websocket/server.go - SendToNode() 函数发送指令消息到节点
type WSInstructionsMessage struct {
	// Type 是消息类型，通常为"instructions"
	Type string `json:"type"`
	// Data 是指令数据，可以是基础 Instruction 数组或具体指令类型数组
	// 使用 any 类型支持多种指令类型：NavigateInstruction, ExecuteScriptInstruction, FindElementInstruction等
	// 客户端可以根据每个指令的 type 字段解析为对应的具体类型
	Data any `json:"data"`
}

// WSInstructionsResponse 是WebSocket指令执行结果消息结构
//
// 业务逻辑：用于在WebSocket连接中传输指令执行结果，支持批量返回多个指令的执行结果，
// 实现指令执行结果的异步返回，支持指令执行的可追溯性和错误诊断。
//
// 实现方式：使用结构体定义消息类型和指令结果数据，通过JSON序列化传输，
// Type字段固定为"instructions"，Data字段包含InstructionResults对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeInstructions，用于消息类型路由
//   - Data字段包含InstructionResults对象，包含标签页ID和指令执行结果列表
//   - 结果数组中的结果顺序可能与指令发送顺序不同，需要根据InstructionID匹配
//   - 所有结果都属于同一个标签页，不同标签页的结果需要分别返回
//
// 相关代码：
//   - internal/websocket/server.go - handleInstructionsMessage() 函数接收并处理指令执行结果
//   - internal/manager/instruction_result_manager.go - AddResult() 函数存储指令执行结果
type WSInstructionsResponse struct {
	// Type 是消息类型，通常为"instructions"
	Type string `json:"type"`
	// Data 是指令执行结果数据，包含InstructionResults对象
	Data InstructionResults `json:"data"`
}

// WSCDPMessage 是WebSocket CDP命令消息结构
//
// 业务逻辑：用于在WebSocket连接中传输CDP命令，支持向浏览器节点发送底层CDP命令，
// 实现对Chrome浏览器的直接控制，支持页面导航、脚本执行、DOM操作等高级浏览器功能。
//
// 实现方式：使用结构体定义消息类型和CDP命令数据，通过JSON序列化传输，
// Type字段固定为"cdp"，Data字段包含CDPCommand对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeCDP，用于消息类型路由
//   - Data字段包含完整的CDP命令信息，包括命令类型、ID和命令数据
//   - CDP命令通过WebSocket异步发送，需要通过ID匹配对应的执行结果
//   - CDP命令支持Chrome DevTools Protocol的所有功能，功能强大但需要了解CDP协议
//
// 相关代码：
//   - internal/logic/cdp/cdp.go - CDP() 函数构建并发送WSCDPMessage
//   - internal/websocket/server.go - SendToNode() 函数发送CDP命令消息到节点
type WSCDPMessage struct {
	// Type 是消息类型，通常为"cdp"
	Type string `json:"type"`
	// Data 是CDP命令数据，包含CDPCommand对象
	Data CDPCommand `json:"data"`
}

// WSCDPResponse 是WebSocket CDP命令执行结果消息结构
//
// 业务逻辑：用于在WebSocket连接中传输CDP命令执行结果，支持从浏览器节点返回CDP命令执行状态和返回数据，
// 实现CDP命令的异步执行模式，通过ID匹配对应的命令请求，实现请求-响应模式的CDP命令交互。
//
// 实现方式：使用结构体定义消息类型和CDP结果数据，通过JSON序列化传输，
// Type字段固定为"cdp"，Data字段包含CDPResult对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeCDP，用于消息类型路由
//   - Data字段包含CDP命令执行结果，包括命令类型、ID、成功标志和返回数据
//   - 结果通过CDPResultManager管理，支持超时等待机制（默认5分钟）
//   - 结果是一次性消费的，获取后会被删除，多个等待者只有第一个能获取到结果
//
// 相关代码：
//   - internal/websocket/server.go - handleCDPMessage() 函数接收并处理CDP命令执行结果
//   - internal/manager/cdp_result_manager.go - AddResult() 函数存储CDP命令执行结果
type WSCDPResponse struct {
	// Type 是消息类型，通常为"cdp"
	Type string `json:"type"`
	// Data 是CDP命令执行结果数据，包含CDPResult对象
	Data CDPResult `json:"data"`
}

// WSHTTPMessage 是WebSocket HTTP请求消息结构
//
// 业务逻辑：用于在WebSocket连接中传输HTTP请求，支持向浏览器节点发送HTTP请求命令，
// 实现在浏览器环境中执行HTTP请求，支持代理转发、CORS绕过等场景。
//
// 实现方式：使用结构体定义消息类型和HTTP请求数据，通过JSON序列化传输，
// Type字段固定为"http"，Data字段包含HttpMessage对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeHTTP，用于消息类型路由
//   - Data字段包含完整的HTTP请求信息，包括请求类型、ID和请求数据
//   - HTTP请求通过WebSocket异步发送，需要通过ID匹配对应的执行结果
//   - HTTP请求在浏览器环境中执行，可以绕过CORS限制，获取远程资源
//
// 相关代码：
//   - internal/logic/http/http.go - HTTP() 函数构建并发送WSHTTPMessage
//   - internal/websocket/server.go - SendToNode() 函数发送HTTP请求消息到节点
type WSHTTPMessage struct {
	// Type 是消息类型，通常为"http"
	Type string `json:"type"`
	// Data 是HTTP请求数据，包含HttpMessage对象
	Data HttpMessage `json:"data"`
}

// WSHTTPResponse 是WebSocket HTTP请求执行结果消息结构
//
// 业务逻辑：用于在WebSocket连接中传输HTTP请求执行结果，支持从浏览器节点返回HTTP请求执行状态和响应数据，
// 实现HTTP请求的异步执行模式，通过ID匹配对应的请求消息，实现请求-响应模式的HTTP请求交互。
//
// 实现方式：使用结构体定义消息类型和HTTP结果数据，通过JSON序列化传输，
// Type字段固定为"http"，Data字段包含HttpResult对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeHTTP，用于消息类型路由
//   - Data字段包含HTTP请求执行结果，包括请求类型、ID、成功标志和响应数据
//   - 结果通过HTTPResultManager管理，支持超时等待机制
//   - 结果是一次性消费的，获取后会被删除，多个等待者只有第一个能获取到结果
//
// 相关代码：
//   - internal/websocket/server.go - handleHTTPMessage() 函数接收并处理HTTP请求执行结果
//   - internal/manager/http_result_manager.go - AddResult() 函数存储HTTP请求执行结果
type WSHTTPResponse struct {
	// Type 是消息类型，通常为"http"
	Type string `json:"type"`
	// Data 是HTTP请求执行结果数据，包含HttpResult对象
	Data HttpResult `json:"data"`
}

// LogMessageData 是日志消息的数据结构
//
// 业务逻辑：定义客户端发送的日志消息的数据结构，包含日志消息内容、级别、时间戳和来源等信息，
// 用于客户端向服务器传输日志信息，实现远程日志收集和监控功能。
//
// 实现方式：使用结构体定义日志消息的各个字段，通过JSON序列化传输，
// Message和Level字段为必需，Timestamp和Source字段为可选。
//
// 注意事项：
//   - Message字段为必需，包含日志的具体内容
//   - Level字段为必需，使用字符串表示日志级别（DEBUG、INFO、WARN、ERROR）
//   - Timestamp字段为可选，如果未提供则由服务器端生成
//   - Source字段为可选，用于标识日志来源（如模块名、函数名），便于定位问题
//
// 相关代码：
//   - internal/websocket/server.go - handleLogMessage() 函数处理日志消息
//   - internal/manager/log_result_manager.go - AddLog() 函数存储日志
type LogMessageData struct {
	// Message 是日志消息内容，包含日志的具体信息
	Message string `json:"message"`
	// Level 是日志级别，用于分类日志（DEBUG、INFO、WARN、ERROR）
	Level string `json:"level"`
	// Timestamp 是日志时间戳，单位为毫秒，如果未提供则由服务器端生成
	Timestamp int64 `json:"timestamp,omitempty"`
	// Source 是日志来源，用于标识日志产生的模块或函数，便于定位问题
	Source string `json:"source,omitempty"`
}

// WSLogMessage 是WebSocket日志消息结构
//
// 业务逻辑：用于在WebSocket连接中传输日志信息，支持客户端向服务器发送日志消息，
// 实现远程日志收集和监控功能，便于服务器端统一管理和监控客户端运行状态。
//
// 实现方式：使用结构体定义消息类型和日志数据，通过JSON序列化传输，
// Type字段固定为"log"，Data字段包含LogMessageData对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeLog，用于消息类型路由
//   - Data字段包含完整的日志信息，包括消息、级别、时间戳和来源
//   - 日志消息由客户端主动发送，服务器接收后存储到LogResultManager
//   - 生产环境建议客户端仅发送WARN和ERROR级别的日志，减少网络传输
//
// 相关代码：
//   - internal/websocket/server.go - handleLogMessage() 函数接收并处理日志消息
//   - internal/manager/log_result_manager.go - AddLog() 函数存储日志
type WSLogMessage struct {
	// Type 是消息类型，通常为"log"
	Type string `json:"type"`
	// Data 是日志消息数据，包含LogMessageData对象
	Data LogMessageData `json:"data"`
}

// LoggerMessageData 是Logger控制消息的数据结构
//
// 业务逻辑：定义服务器向客户端发送的Logger控制消息的数据结构，用于动态控制客户端的Logger开关，
// 实现日志传输的动态控制，减少不必要的网络流量，优化系统性能。
//
// 实现方式：使用结构体定义Enable字段，通过JSON序列化传输，
// Enable字段为必需，true表示开启Logger，false表示关闭Logger。
//
// 注意事项：
//   - Enable字段为必需，true表示开启Logger，客户端开始发送日志消息
//   - Enable字段为false时，客户端停止发送日志消息，减少网络传输
//   - 服务器可以根据需要动态控制客户端的日志传输，优化系统性能
//
// 相关代码：
//   - internal/websocket/server.go - handleLoggerMessage() 函数处理Logger控制消息
//   - internal/websocket/server.go - SendToNode() 函数发送Logger控制消息
type LoggerMessageData struct {
	// Enable 表示是否开启Logger，true表示开启Logger，false表示关闭Logger
	Enable bool `json:"enable"`
}

// WSLoggerMessage 是WebSocket Logger控制消息结构
//
// 业务逻辑：用于在WebSocket连接中传输Logger控制消息，支持服务器向客户端发送Logger开关控制命令，
// 实现日志传输的动态控制，减少不必要的网络流量，优化系统性能。
//
// 实现方式：使用结构体定义消息类型和Logger控制数据，通过JSON序列化传输，
// Type字段固定为"logger"，Data字段包含LoggerMessageData对象。
//
// 注意事项：
//   - Type字段必须为consts.MsgTypeLogger，用于消息类型路由
//   - Data字段包含Logger控制信息，Enable字段控制Logger的开关
//   - Logger控制消息由服务器主动发送，客户端收到后根据Enable字段决定是否发送日志
//   - 服务器可以根据系统负载、日志级别等条件动态控制客户端的日志传输
//
// 相关代码：
//   - internal/websocket/server.go - handleLoggerMessage() 函数处理Logger控制消息
//   - internal/websocket/server.go - SendToNode() 函数发送Logger控制消息
type WSLoggerMessage struct {
	// Type 是消息类型，通常为"logger"
	Type string `json:"type"`
	// Data 是Logger控制消息数据，包含LoggerMessageData对象
	Data LoggerMessageData `json:"data"`
}
