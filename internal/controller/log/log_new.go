package log

import (
	"context"

	v1 "autogo/api/log/v1"
	logic "autogo/internal/logic/log"

	"github.com/gogf/gf/v2/frame/g"
)

// LogList 处理获取节点日志列表的HTTP请求
//
// 业务逻辑：接收客户端发起的获取节点日志列表请求，查询指定节点的所有日志条目，
// 实现日志监控和管理功能，支持日志的完整查看功能，满足问题排查和系统监控的需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的LogList方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点ID必须有效，否则逻辑层会返回错误
//   - 如果节点不存在或没有日志，返回空列表和总数为0
//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
//   - 日志查询是同步的，直接从日志管理器中获取
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 获取日志列表的请求参数，包含节点ID
//
// 返回值：
//   - res: 日志列表响应，包含日志列表和总数
//   - err: 错误信息，如果节点不存在或其他错误时返回
//
// 相关代码：
//   - internal/logic/log/log.go - LogList() 方法实现业务逻辑
//   - internal/manager/log_result_manager.go - 日志管理器
func (c *ControllerV1) LogList(ctx context.Context, req *v1.LogListReq) (res *v1.LogListRes, err error) {
	g.Log().Infof(ctx, "收到获取节点日志列表请求: node_id=%s", req.NodeID)
	return logic.New().LogList(ctx, req)
}

// LogListByLevel 处理按级别获取节点日志列表的HTTP请求
//
// 业务逻辑：接收客户端发起的按级别获取节点日志列表请求，根据日志级别过滤日志，查询指定节点的指定级别日志条目，
// 实现日志监控和管理功能，支持按级别查看日志，满足问题排查和系统监控的需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的LogListByLevel方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点ID和日志级别必须有效，否则逻辑层会返回错误
//   - 日志级别必须是有效的值（DEBUG、INFO、WARN、ERROR）
//   - 如果节点不存在或没有匹配的日志，返回空列表和总数为0
//   - 日志查询是同步的，直接从日志管理器中获取
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 按级别获取日志列表的请求参数，包含节点ID和日志级别
//
// 返回值：
//   - res: 日志列表响应，包含日志列表和总数
//   - err: 错误信息，如果节点不存在、日志级别无效或其他错误时返回
//
// 相关代码：
//   - internal/logic/log/log.go - LogListByLevel() 方法实现业务逻辑
//   - internal/manager/log_result_manager.go - 日志管理器
func (c *ControllerV1) LogListByLevel(ctx context.Context, req *v1.LogListByLevelReq) (res *v1.LogListByLevelRes, err error) {
	g.Log().Infof(ctx, "收到按级别获取节点日志列表请求: node_id=%s, level=%s", req.NodeID, req.Level)
	return logic.New().LogListByLevel(ctx, req)
}

// LogListByTimeRange 处理按时间范围获取节点日志列表的HTTP请求
//
// 业务逻辑：接收客户端发起的按时间范围获取节点日志列表请求，根据时间范围过滤日志，查询指定节点的指定时间范围内的日志条目，
// 实现日志监控和管理功能，支持按时间范围查看日志，满足问题排查和系统监控的需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的LogListByTimeRange方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点ID、开始时间和结束时间必须有效，否则逻辑层会返回错误
//   - 开始时间必须小于等于结束时间，否则逻辑层会返回错误
//   - 时间戳都是毫秒时间戳
//   - 如果节点不存在或没有匹配的日志，返回空列表和总数为0
//   - 日志查询是同步的，直接从日志管理器中获取
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 按时间范围获取日志列表的请求参数，包含节点ID、开始时间和结束时间
//
// 返回值：
//   - res: 日志列表响应，包含日志列表和总数
//   - err: 错误信息，如果节点不存在、时间范围无效或其他错误时返回
//
// 相关代码：
//   - internal/logic/log/log.go - LogListByTimeRange() 方法实现业务逻辑
//   - internal/manager/log_result_manager.go - 日志管理器
func (c *ControllerV1) LogListByTimeRange(ctx context.Context, req *v1.LogListByTimeRangeReq) (res *v1.LogListByTimeRangeRes, err error) {
	g.Log().Infof(ctx, "收到按时间范围获取节点日志列表请求: node_id=%s, start_time=%d, end_time=%d", req.NodeID, req.StartTime, req.EndTime)
	return logic.New().LogListByTimeRange(ctx, req)
}

// LogClear 处理清空节点日志的HTTP请求
//
// 业务逻辑：接收客户端发起的清空节点日志请求，删除指定节点的所有日志，释放内存资源，
// 实现日志管理功能，支持日志清理，满足内存管理和日志重置的需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的LogClear方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点ID必须有效，否则逻辑层会返回错误
//   - 清空后无法恢复日志，操作不可逆
//   - 如果节点不存在，操作不会报错，但不会产生任何效果
//   - 清空操作是同步的，直接从日志管理器中清空
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 清空日志的请求参数，包含节点ID
//
// 返回值：
//   - res: 清空日志的响应，包含操作结果消息
//   - err: 错误信息，如果节点不存在或其他错误时返回
//
// 相关代码：
//   - internal/logic/log/log.go - LogClear() 方法实现业务逻辑
//   - internal/manager/log_result_manager.go - 日志管理器
func (c *ControllerV1) LogClear(ctx context.Context, req *v1.LogClearReq) (res *v1.LogClearRes, err error) {
	g.Log().Infof(ctx, "收到清空节点日志请求: node_id=%s", req.NodeID)
	return logic.New().LogClear(ctx, req)
}

// LogEnable 处理开启/关闭节点日志输出的HTTP请求
//
// 业务逻辑：接收客户端发起的开启/关闭节点日志输出请求，通过WebSocket向指定节点发送Logger控制消息，
// 控制客户端是否向服务器发送日志消息，实现日志传输的动态控制，减少不必要的网络流量，优化系统性能。
//
// 实现方式：记录请求日志后，直接调用逻辑层的LogEnable方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点ID和enable参数必须有效，否则逻辑层会返回错误
//   - 节点必须在线，否则会返回错误
//   - enable为true表示开启日志输出，false表示关闭日志输出
//   - 消息通过WebSocket异步发送，客户端收到后会立即生效
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 开启/关闭日志输出的请求参数，包含节点ID和enable标志
//
// 返回值：
//   - res: 开启/关闭日志输出的响应，包含操作结果消息
//   - err: 错误信息，如果节点不在线、发送失败或其他错误时返回
//
// 相关代码：
//   - internal/logic/log/log.go - LogEnable() 方法实现业务逻辑
//   - internal/websocket/server.go - SendToNode() 方法发送WebSocket消息
func (c *ControllerV1) LogEnable(ctx context.Context, req *v1.LogEnableReq) (res *v1.LogEnableRes, err error) {
	g.Log().Infof(ctx, "收到开启/关闭节点日志输出请求: node_id=%s, enable=%v", req.NodeID, req.Enable)
	return logic.New().LogEnable(ctx, req)
}
