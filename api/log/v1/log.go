// Package v1 定义了日志管理API的v1版本请求和响应结构
//
// 业务逻辑：提供日志管理的HTTP API接口定义，接收客户端请求并查询节点日志信息，
// 实现日志列表查询、按级别过滤、按时间范围过滤和日志清理功能，满足日志监控和管理需求。
//
// 实现方式：使用GoFrame框架的API定义结构，通过g.Meta标签定义路由元数据，包括API路径、HTTP方法、标签和摘要信息，
// 支持查询参数（节点ID、日志级别、时间范围等），通过日志管理器获取日志信息，实现日志信息的查询和管理功能。
//
// 注意事项：
//   - 日志信息存储在内存中，服务重启后日志信息会丢失
//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
//   - 日志数量限制为每个节点最多10000条，超过会自动删除最旧的日志
//   - 日志默认30分钟过期，节点发送心跳时会更新过期时间
//
// 相关代码：
//   - internal/controller/log/log.go - 日志控制器实现
//   - internal/logic/log/log.go - 日志管理逻辑层
//   - internal/manager/log_result_manager.go - 日志管理器
//   - internal/websocket/server.go - WebSocket服务器接收日志消息
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// LogListReq 是获取节点日志列表的请求结构
//
// 业务逻辑：定义获取节点日志列表的请求参数，用于查询指定节点的所有日志条目，
// 实现日志监控和管理功能，支持查看节点的运行日志，满足问题排查和系统监控的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/log/list，方法为GET，标签为Log，
// 节点ID从URL查询参数中获取，必填项，通过日志管理器查询节点的日志列表。
//
// 注意事项：
//   - node_id是必填项，必须存在于URL查询参数中
//   - 如果节点不存在或没有日志，返回空列表
//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
//
// 相关代码：
//   - internal/controller/log/log.go - LogList方法处理此请求
//   - internal/logic/log/log.go - GetLogList函数查询日志列表
//   - internal/manager/log_result_manager.go - GetLogs方法获取节点日志
type LogListReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/log/list
	// method: HTTP方法为GET
	// tags: API标签为Log，用于API文档分组
	// summary: API摘要为"获取节点日志列表"
	g.Meta `path:"/api/log/list" tags:"Log" method:"get" summary:"获取节点日志列表"`
	// NodeID 是节点的唯一标识符，用于查询该节点的日志
	// in:"query" 表示该参数来自URL查询参数
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"query" v:"required" dc:"节点ID"`
}

// LogListRes 是获取节点日志列表的响应结构
//
// 业务逻辑：返回节点日志列表查询结果，包含日志条目列表和总数，用于展示指定节点的所有日志，
// 实现日志监控和管理功能，支持日志查看，满足问题排查和系统监控的需求。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，包含日志列表和总数，
// 日志列表使用LogEntry结构体数组，通过日志管理器查询节点日志并构建响应，支持空列表和单页数据展示。
//
// 注意事项：
//   - list包含节点的所有日志条目，按时间顺序排列
//   - total表示日志总数，用于显示日志数量
//   - 如果节点不存在或没有日志，list为空数组，total为0
//
// 相关代码：
//   - internal/controller/log/log.go - LogList方法返回此响应
//   - internal/logic/log/log.go - GetLogList函数构建此响应
//   - LogEntry结构体 - 日志条目结构定义
type LogListRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// List 是日志条目列表，包含节点的所有日志信息
	List []LogEntry `json:"list" dc:"日志列表"`
	// Total 是日志总数
	Total int `json:"total" dc:"日志总数"`
}

// LogEntry 是日志条目结构，表示一条日志信息
//
// 业务逻辑：定义日志条目的结构，用于在API响应中返回日志的详细信息，包括消息、级别、时间戳和来源，
// 实现日志信息的标准化展示，满足日志监控和管理功能的需求，支持日志列表和日志详情查询。
//
// 实现方式：使用标准结构体定义日志条目字段，包含消息、级别、时间戳和来源，通过JSON标签定义序列化格式，
// 从日志管理器的日志实体中提取信息并构建响应，支持日志列表和日志详情两种场景。
//
// 注意事项：
//   - message表示日志消息内容，包含日志的具体信息
//   - level是日志级别，用于分类日志（DEBUG、INFO、WARN、ERROR）
//   - timestamp是日志时间戳，单位为毫秒，用于记录日志产生的时间
//   - source是日志来源，用于标识日志产生的模块或函数，可选字段
//
// 相关代码：
//   - internal/model/entity/log.go - LogEntry结构体定义
//   - internal/manager/log_result_manager.go - 日志管理器存储日志信息
type LogEntry struct {
	// Message 是日志消息内容，包含日志的具体信息
	Message string `json:"message" dc:"日志消息"`
	// Level 是日志级别，用于分类日志（DEBUG、INFO、WARN、ERROR）
	Level string `json:"level" dc:"日志级别"`
	// Timestamp 是日志时间戳，单位为毫秒，用于记录日志产生的时间
	Timestamp int64 `json:"timestamp" dc:"时间戳"`
	// Source 是日志来源，用于标识日志产生的模块或函数，可选字段
	Source string `json:"source,omitempty" dc:"日志来源"`
}

// LogListByLevelReq 是按级别获取节点日志列表的请求结构
//
// 业务逻辑：定义按级别获取节点日志列表的请求参数，根据日志级别过滤日志，用于查看特定级别的日志，
// 实现日志监控和管理功能，支持按级别查看日志，满足问题排查和系统监控的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/log/list-by-level，方法为GET，标签为Log，
// 节点ID和日志级别从URL查询参数中获取，必填项，通过日志管理器查询指定级别的日志列表。
//
// 注意事项：
//   - node_id是必填项，必须存在于URL查询参数中
//   - level是必填项，必须是有效的日志级别（DEBUG、INFO、WARN、ERROR）
//   - 如果节点不存在或没有匹配的日志，返回空列表
//
// 相关代码：
//   - internal/controller/log/log.go - LogListByLevel方法处理此请求
//   - internal/logic/log/log.go - GetLogListByLevel函数查询日志列表
//   - internal/manager/log_result_manager.go - GetLogsByLevel方法获取节点日志
type LogListByLevelReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/log/list-by-level
	// method: HTTP方法为GET
	// tags: API标签为Log，用于API文档分组
	// summary: API摘要为"按级别获取节点日志列表"
	g.Meta `path:"/api/log/list-by-level" tags:"Log" method:"get" summary:"按级别获取节点日志列表"`
	// NodeID 是节点的唯一标识符，用于查询该节点的日志
	// in:"query" 表示该参数来自URL查询参数
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"query" v:"required" dc:"节点ID"`
	// Level 是日志级别，用于过滤日志（DEBUG、INFO、WARN、ERROR）
	// in:"query" 表示该参数来自URL查询参数
	// v:"required|in:DEBUG,INFO,WARN,ERROR" 表示该参数为必填项，且必须是有效的日志级别
	// dc:"日志级别" 是参数描述，用于API文档
	Level string `json:"level" in:"query" v:"required|in:DEBUG,INFO,WARN,ERROR" dc:"日志级别"`
}

// LogListByLevelRes 是按级别获取节点日志列表的响应结构
//
// 业务逻辑：返回按级别过滤的节点日志列表查询结果，包含日志条目列表和总数，用于展示指定节点的指定级别日志，
// 实现日志监控和管理功能，支持按级别查看日志，满足问题排查和系统监控的需求。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，包含日志列表和总数，
// 日志列表使用LogEntry结构体数组，通过日志管理器查询节点日志并过滤，支持空列表和单页数据展示。
//
// 注意事项：
//   - list包含节点的指定级别的所有日志条目，按时间顺序排列
//   - total表示匹配的日志总数，用于显示日志数量
//   - 如果节点不存在或没有匹配的日志，list为空数组，total为0
//
// 相关代码：
//   - internal/controller/log/log.go - LogListByLevel方法返回此响应
//   - internal/logic/log/log.go - GetLogListByLevel函数构建此响应
//   - LogEntry结构体 - 日志条目结构定义
type LogListByLevelRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// List 是日志条目列表，包含节点的指定级别的所有日志信息
	List []LogEntry `json:"list" dc:"日志列表"`
	// Total 是匹配的日志总数
	Total int `json:"total" dc:"日志总数"`
}

// LogListByTimeRangeReq 是按时间范围获取节点日志列表的请求结构
//
// 业务逻辑：定义按时间范围获取节点日志列表的请求参数，根据时间范围过滤日志，用于查看特定时间段的日志，
// 实现日志监控和管理功能，支持按时间范围查看日志，满足问题排查和系统监控的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/log/list-by-time-range，方法为GET，标签为Log，
// 节点ID、开始时间和结束时间从URL查询参数中获取，必填项，通过日志管理器查询指定时间范围的日志列表。
//
// 注意事项：
//   - node_id是必填项，必须存在于URL查询参数中
//   - start_time和end_time都是必填项，必须是有效的毫秒时间戳
//   - start_time应该小于end_time，否则返回空列表
//   - 时间范围包含开始时间和结束时间（闭区间）
//
// 相关代码：
//   - internal/controller/log/log.go - LogListByTimeRange方法处理此请求
//   - internal/logic/log/log.go - GetLogListByTimeRange函数查询日志列表
//   - internal/manager/log_result_manager.go - GetLogsByTimeRange方法获取节点日志
type LogListByTimeRangeReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/log/list-by-time-range
	// method: HTTP方法为GET
	// tags: API标签为Log，用于API文档分组
	// summary: API摘要为"按时间范围获取节点日志列表"
	g.Meta `path:"/api/log/list-by-time-range" tags:"Log" method:"get" summary:"按时间范围获取节点日志列表"`
	// NodeID 是节点的唯一标识符，用于查询该节点的日志
	// in:"query" 表示该参数来自URL查询参数
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"query" v:"required" dc:"节点ID"`
	// StartTime 是开始时间戳，单位为毫秒，用于过滤日志的起始时间
	// in:"query" 表示该参数来自URL查询参数
	// v:"required|integer|min:0" 表示该参数为必填项，必须是整数，且大于等于0
	// dc:"开始时间戳" 是参数描述，用于API文档
	StartTime int64 `json:"start_time" in:"query" v:"required|integer|min:0" dc:"开始时间戳"`
	// EndTime 是结束时间戳，单位为毫秒，用于过滤日志的结束时间
	// in:"query" 表示该参数来自URL查询参数
	// v:"required|integer|min:0" 表示该参数为必填项，必须是整数，且大于等于0
	// dc:"结束时间戳" 是参数描述，用于API文档
	EndTime int64 `json:"end_time" in:"query" v:"required|integer|min:0" dc:"结束时间戳"`
}

// LogListByTimeRangeRes 是按时间范围获取节点日志列表的响应结构
//
// 业务逻辑：返回按时间范围过滤的节点日志列表查询结果，包含日志条目列表和总数，用于展示指定节点的指定时间范围日志，
// 实现日志监控和管理功能，支持按时间范围查看日志，满足问题排查和系统监控的需求。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，包含日志列表和总数，
// 日志列表使用LogEntry结构体数组，通过日志管理器查询节点日志并过滤，支持空列表和单页数据展示。
//
// 注意事项：
//   - list包含节点的指定时间范围内的所有日志条目，按时间顺序排列
//   - total表示匹配的日志总数，用于显示日志数量
//   - 如果节点不存在或没有匹配的日志，list为空数组，total为0
//
// 相关代码：
//   - internal/controller/log/log.go - LogListByTimeRange方法返回此响应
//   - internal/logic/log/log.go - GetLogListByTimeRange函数构建此响应
//   - LogEntry结构体 - 日志条目结构定义
type LogListByTimeRangeRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// List 是日志条目列表，包含节点的指定时间范围内的所有日志信息
	List []LogEntry `json:"list" dc:"日志列表"`
	// Total 是匹配的日志总数
	Total int `json:"total" dc:"日志总数"`
}

// LogClearReq 是清空节点日志的请求结构
//
// 业务逻辑：定义清空节点日志的请求参数，用于删除指定节点的所有日志，释放内存资源，
// 实现日志管理功能，支持日志清理，满足内存管理和日志重置的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/log/clear，方法为DELETE，标签为Log，
// 节点ID从URL查询参数中获取，必填项，通过日志管理器清空节点的日志列表。
//
// 注意事项：
//   - node_id是必填项，必须存在于URL查询参数中
//   - 清空后无法恢复日志，操作不可逆
//   - 如果节点不存在，操作不会报错，但不会产生任何效果
//
// 相关代码：
//   - internal/controller/log/log.go - LogClear方法处理此请求
//   - internal/logic/log/log.go - ClearLogs函数清空日志
//   - internal/manager/log_result_manager.go - ClearLogs方法清空节点日志
type LogClearReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/log/clear
	// method: HTTP方法为DELETE
	// tags: API标签为Log，用于API文档分组
	// summary: API摘要为"清空节点日志"
	g.Meta `path:"/api/log/clear" tags:"Log" method:"delete" summary:"清空节点日志"`
	// NodeID 是节点的唯一标识符，用于清空该节点的日志
	// in:"query" 表示该参数来自URL查询参数
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"query" v:"required" dc:"节点ID"`
}

// LogClearRes 是清空节点日志的响应结构
//
// 业务逻辑：返回清空节点日志的操作结果，用于确认日志已成功清空，
// 实现日志管理功能，支持日志清理，满足内存管理和日志重置的需求。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，包含操作结果消息，
// 通过日志管理器清空节点日志并返回成功响应。
//
// 注意事项：
//   - 清空操作成功后，节点的日志列表将为空
//   - 如果节点不存在，操作不会报错，但不会产生任何效果
//
// 相关代码：
//   - internal/controller/log/log.go - LogClear方法返回此响应
//   - internal/logic/log/log.go - ClearLogs函数构建此响应
type LogClearRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// Message 是操作结果消息，用于确认操作已成功完成
	Message string `json:"message" dc:"操作结果消息"`
}

// LogEnableReq 是开启/关闭节点日志输出的请求结构
//
// 业务逻辑：定义开启/关闭节点日志输出的请求参数，用于控制客户端是否向服务器发送日志消息，
// 实现日志传输的动态控制，减少不必要的网络流量，优化系统性能。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/log/enable，方法为POST，标签为Log，
// 节点ID和enable参数从请求体中获取，必填项，通过WebSocket服务器向节点发送Logger控制消息。
//
// 注意事项：
//   - node_id是必填项，必须存在于请求体中
//   - enable是必填项，true表示开启日志输出，false表示关闭日志输出
//   - 节点必须在线，否则会返回错误
//   - 消息通过WebSocket异步发送，客户端收到后会更新Logger状态
//
// 相关代码：
//   - internal/controller/log/log.go - LogEnable方法处理此请求
//   - internal/logic/log/log.go - LogEnable函数发送Logger控制消息
//   - internal/websocket/server.go - SendToNode方法发送WebSocket消息
type LogEnableReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/log/enable
	// method: HTTP方法为POST
	// tags: API标签为Log，用于API文档分组
	// summary: API摘要为"开启/关闭节点日志输出"
	g.Meta `path:"/api/log/enable" tags:"Log" method:"post" summary:"开启/关闭节点日志输出"`
	// NodeID 是节点的唯一标识符，用于指定要控制的节点
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" v:"required" dc:"节点ID"`
	// Enable 表示是否开启日志输出，true表示开启，false表示关闭
	// v:"required|boolean" 表示该参数为必填项，且必须是布尔值
	// dc:"是否开启日志输出" 是参数描述，用于API文档
	Enable bool `json:"enable" v:"required|boolean" dc:"是否开启日志输出"`
}

// LogEnableRes 是开启/关闭节点日志输出的响应结构
//
// 业务逻辑：返回开启/关闭节点日志输出的操作结果，用于确认Logger控制消息已成功发送，
// 实现日志传输的动态控制，减少不必要的网络流量，优化系统性能。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，包含操作结果消息，
// 通过WebSocket服务器发送Logger控制消息并返回成功响应。
//
// 注意事项：
//   - 操作成功后，客户端会根据enable参数更新Logger状态
//   - 如果节点不在线，操作会返回错误
//   - 消息通过WebSocket异步发送，客户端收到后会立即生效
//
// 相关代码：
//   - internal/controller/log/log.go - LogEnable方法返回此响应
//   - internal/logic/log/log.go - LogEnable函数构建此响应
type LogEnableRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// Message 是操作结果消息，用于确认操作已成功完成
	Message string `json:"message" dc:"操作结果消息"`
}
