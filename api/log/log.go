// Package log 定义了日志管理相关的API接口
//
// 业务逻辑：提供日志管理的API接口定义，接收客户端请求并查询节点日志信息，
// 实现日志列表查询、按级别过滤、按时间范围过滤和日志清理功能，满足日志监控和管理需求。
//
// 实现方式：使用GoFrame框架的接口定义模式，定义API接口契约，由控制器层实现接口，
// 通过依赖注入方式注册到路由系统，实现接口与实现的分离，支持接口测试和依赖注入。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 所有业务逻辑都在逻辑层实现，接口层只定义契约
//
// 相关代码：
//   - api/log/v1/log.go - API请求和响应结构定义
//   - internal/controller/log/log.go - 日志控制器实现
//   - internal/logic/log/log.go - 日志管理逻辑层
package log

import (
	v1 "autogo/api/log/v1"
	"context"
)

// ILogV1 是日志管理接口，定义了日志管理相关的所有API方法
//
// 业务逻辑：定义日志管理API的接口契约，由控制器层实现，用于处理日志管理的HTTP请求，
// 实现API接口与实现的分离，支持依赖注入和接口测试，满足代码分层和可测试性的需求。
//
// 实现方式：使用Go标准接口定义，包含LogList、LogListByLevel、LogListByTimeRange和LogClear四个方法，
// 接收请求和响应结构体，返回响应和错误，由控制器层实现接口，通过依赖注入方式注册到路由系统。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 方法签名必须与控制器实现一致
//
// 相关代码：
//   - internal/controller/log/log.go - 日志控制器实现此接口
//   - api/log/v1/log.go - 请求和响应结构体定义
type ILogV1 interface {
	// LogList 获取节点的日志列表
	//
	// 业务逻辑：接收节点ID，查询指定节点的所有日志条目，用于日志查看和问题排查，
	// 实现日志监控和管理功能，支持日志的完整查看功能。
	//
	// 实现方式：调用逻辑层LogList方法，通过日志管理器查询节点的所有日志，
	// 将日志实体对象转换为API响应格式，返回包含总数和列表的响应对象。
	//
	// 注意事项：
	//   - node_id是必填项，必须存在于URL查询参数中
	//   - 如果节点不存在或没有日志，返回空列表和总数为0
	//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
	//
	// 相关代码：
	//   - internal/logic/log/log.go - LogList方法
	//   - internal/manager/log_result_manager.go - GetLogs方法获取日志
	LogList(ctx context.Context, req *v1.LogListReq) (res *v1.LogListRes, err error)

	// LogListByLevel 按级别获取节点的日志列表
	//
	// 业务逻辑：接收节点ID和日志级别，查询指定节点的指定级别日志条目，用于按级别查看日志，
	// 实现日志监控和管理功能，支持日志的级别过滤功能。
	//
	// 实现方式：调用逻辑层LogListByLevel方法，通过日志管理器查询节点的指定级别日志，
	// 将日志实体对象转换为API响应格式，返回包含总数和列表的响应对象。
	//
	// 注意事项：
	//   - node_id和level都是必填项，必须存在于URL查询参数中
	//   - level必须是有效的日志级别（DEBUG、INFO、WARN、ERROR）
	//   - 如果节点不存在或没有匹配的日志，返回空列表和总数为0
	//
	// 相关代码：
	//   - internal/logic/log/log.go - LogListByLevel方法
	//   - internal/manager/log_result_manager.go - GetLogsByLevel方法获取日志
	LogListByLevel(ctx context.Context, req *v1.LogListByLevelReq) (res *v1.LogListByLevelRes, err error)

	// LogListByTimeRange 按时间范围获取节点的日志列表
	//
	// 业务逻辑：接收节点ID、开始时间和结束时间，查询指定节点的指定时间范围内的日志条目，用于查看特定时间段的日志，
	// 实现日志监控和管理功能，支持日志的时间范围过滤功能。
	//
	// 实现方式：调用逻辑层LogListByTimeRange方法，通过日志管理器查询节点的指定时间范围日志，
	// 将日志实体对象转换为API响应格式，返回包含总数和列表的响应对象。
	//
	// 注意事项：
	//   - node_id、start_time和end_time都是必填项，必须存在于URL查询参数中
	//   - start_time和end_time都是毫秒时间戳，start_time应该小于等于end_time
	//   - 如果节点不存在或没有匹配的日志，返回空列表和总数为0
	//
	// 相关代码：
	//   - internal/logic/log/log.go - LogListByTimeRange方法
	//   - internal/manager/log_result_manager.go - GetLogsByTimeRange方法获取日志
	LogListByTimeRange(ctx context.Context, req *v1.LogListByTimeRangeReq) (res *v1.LogListByTimeRangeRes, err error)

	// LogClear 清空节点的日志
	//
	// 业务逻辑：接收节点ID，清空指定节点的所有日志，释放内存资源，用于日志重置和内存管理，
	// 实现日志管理功能，支持日志的清理功能。
	//
	// 实现方式：调用逻辑层LogClear方法，通过日志管理器清空节点的日志列表，
	// 返回操作成功的响应对象，确认日志已成功清空。
	//
	// 注意事项：
	//   - node_id是必填项，必须存在于URL查询参数中
	//   - 清空后无法恢复日志，操作不可逆
	//   - 如果节点不存在，操作不会报错，但不会产生任何效果
	//
	// 相关代码：
	//   - internal/logic/log/log.go - LogClear方法
	//   - internal/manager/log_result_manager.go - ClearLogs方法清空日志
	LogClear(ctx context.Context, req *v1.LogClearReq) (res *v1.LogClearRes, err error)

	// LogEnable 开启/关闭节点的日志输出
	//
	// 业务逻辑：接收节点ID和enable参数，控制客户端是否向服务器发送日志消息，
	// 实现日志传输的动态控制，减少不必要的网络流量，优化系统性能。
	//
	// 实现方式：调用逻辑层LogEnable方法，通过WebSocket服务器向节点发送Logger控制消息，
	// 返回操作成功的响应对象，确认Logger控制消息已成功发送。
	//
	// 注意事项：
	//   - node_id和enable都是必填项，必须存在于请求体中
	//   - enable为true表示开启日志输出，false表示关闭日志输出
	//   - 节点必须在线，否则会返回错误
	//   - 消息通过WebSocket异步发送，客户端收到后会立即生效
	//
	// 相关代码：
	//   - internal/logic/log/log.go - LogEnable方法
	//   - internal/websocket/server.go - SendToNode方法发送WebSocket消息
	LogEnable(ctx context.Context, req *v1.LogEnableReq) (res *v1.LogEnableRes, err error)
}
