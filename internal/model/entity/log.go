// Package entity 定义了日志相关的数据实体结构
// 包括日志条目的结构
package entity

// LogEntry 表示一条日志条目
//
// 业务逻辑：封装单条日志信息，用于记录节点运行过程中的各种事件和状态信息，
// 支持不同级别的日志（DEBUG、INFO、WARN、ERROR），便于问题排查和系统监控。
//
// 实现方式：使用结构体定义日志消息、级别、时间戳和来源，通过JSON序列化传输，
// 日志条目存储在LogResultManager中，按节点ID组织，每个节点的日志是一个列表。
//
// 注意事项：
//   - Message字段为必需，包含日志的具体内容
//   - Level字段为必需，使用字符串表示日志级别（DEBUG、INFO、WARN、ERROR）
//   - Timestamp字段为必需，使用毫秒时间戳，用于记录日志产生的时间
//   - Source字段为可选，用于标识日志来源（如模块名、函数名），便于定位问题
//   - 日志条目按时间顺序添加到列表中，支持按时间查询和过滤
//
// 相关代码：
//   - internal/manager/log_result_manager.go - LogResultManager管理日志的存储和查询
//   - internal/websocket/server.go - handleLogMessage() 函数接收并存储日志
type LogEntry struct {
	// Message 是日志消息内容，包含日志的具体信息
	Message string `json:"message"`
	// Level 是日志级别，用于分类日志（DEBUG、INFO、WARN、ERROR）
	Level string `json:"level"`
	// Timestamp 是日志时间戳，单位为毫秒，用于记录日志产生的时间
	Timestamp int64 `json:"timestamp"`
	// Source 是日志来源，用于标识日志产生的模块或函数，便于定位问题
	Source string `json:"source,omitempty"`
}
