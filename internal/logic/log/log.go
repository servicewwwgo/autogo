// Package log 实现了日志管理相关的业务逻辑
//
// 业务逻辑：提供日志查询和管理功能，包括获取日志列表、按级别过滤、按时间范围过滤和日志清理等，
// 作为控制器层和服务层之间的桥梁，处理业务规则和数据转换，确保API响应格式的一致性。
//
// 实现方式：使用GoFrame框架的分层架构，逻辑层调用服务层获取数据，将实体对象转换为API响应格式，
// 处理业务规则和错误情况，返回标准化的API响应。
//
// 注意事项：
//   - 逻辑层不直接访问数据存储，所有数据通过服务层获取
//   - 日志数据来自内存缓存，应用重启后数据会丢失
//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
//
// 相关代码：
//   - internal/controller/log/log.go - 控制器层调用逻辑层方法
//   - internal/service/manager.go - 服务层提供日志管理器实例
//   - internal/manager/log_result_manager.go - 日志管理器实现
package log

import (
	"context"
	"fmt"

	v1 "autogo/api/log/v1"
	"autogo/internal/consts"
	"autogo/internal/model/entity"
	"autogo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sLog 是日志逻辑实现结构体
//
// 业务逻辑：封装日志管理相关的所有业务逻辑方法，提供日志查询和管理功能
//
// 实现方式：使用空结构体实现，所有方法都是值接收者，无需维护状态
//
// 注意事项：
//   - 结构体不包含任何字段，所有方法都是无状态的
//   - 通过New()函数创建实例，符合GoFrame框架的规范
type sLog struct{}

// SLog 是sLog的别名，用于在controller中嵌入
//
// 业务逻辑：提供日志逻辑层的公共接口，供控制器层嵌入使用
//
// 实现方式：使用类型别名，将sLog暴露为SLog，供控制器层使用
//
// 注意事项：
//   - 此类型用于控制器层的嵌入，保持代码简洁
type SLog = sLog

// New 创建并返回一个新的日志逻辑实例
//
// 业务逻辑：创建日志逻辑层的实例，供控制器层调用，实现依赖注入和实例管理
//
// 实现方式：返回sLog结构体的新实例
//
// 注意事项：
//   - 返回的实例是线程安全的，可以并发使用
//   - 每次调用都返回新实例，但实例之间没有区别
//
// Returns:
//   - *sLog: 日志逻辑实现对象，用于处理日志管理相关的业务逻辑
func New() *sLog {
	return &sLog{}
}

// LogList 获取节点的日志列表
//
// 业务逻辑：提供日志列表查询功能，返回指定节点的所有日志条目，用于日志查看和问题排查，
// 适用于日志监控界面和API接口，支持日志的完整查看功能。获取日志列表后会自动从缓存中删除日志，
// 释放内存资源，实现日志的一次性消费模式。
//
// 实现方式：从服务层获取日志管理器实例，调用GetLogs()方法获取节点的所有日志，
// 将日志实体对象转换为API响应格式的日志条目列表，然后调用ClearLogs()方法从缓存中删除日志，
// 返回包含总数和列表的响应对象。
//
// 注意事项：
//   - 如果节点不存在或没有日志，返回空列表和总数为0
//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
//   - 日志数据来自内存缓存，只返回未过期的日志
//   - 获取日志后会自动从缓存中删除，日志只能获取一次，后续获取将返回空列表
//
// 相关代码：
//   - internal/controller/log/log.go - 控制器调用此方法处理API请求
//   - internal/manager/log_result_manager.go - GetLogs() 方法实现日志查询
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 获取日志列表的请求参数，包含节点ID
//
// Returns:
//   - res: 日志列表响应，包含日志列表和总数
//   - err: 错误信息（如果有）
func (s *sLog) LogList(ctx context.Context, req *v1.LogListReq) (res *v1.LogListRes, err error) {
	nodeID := req.NodeID

	g.Log().Infof(ctx, "开始获取节点日志列表: node_id=%s", nodeID)

	// 业务逻辑：从服务层获取日志管理器实例，用于查询日志数据
	// 实现方式：调用service.GetLogResultManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	logManager := service.GetLogResultManager()

	// 业务逻辑：获取节点的所有日志条目，支持日志的完整查看
	// 实现方式：调用日志管理器的GetLogs()方法，传入节点ID
	// 注意事项：返回的日志列表已按时间顺序排列，最早的在前面
	logEntries := logManager.GetLogs(ctx, nodeID)

	// 业务逻辑：将日志实体对象转换为API响应格式，确保API响应结构的一致性
	// 实现方式：遍历日志实体列表，提取需要的字段（Message、Level、Timestamp、Source）并构建响应对象
	// 注意事项：只提取API需要的字段，不暴露内部实现细节
	list := make([]v1.LogEntry, 0, len(logEntries))
	for _, entry := range logEntries {
		list = append(list, v1.LogEntry{
			Message:   entry.Message,
			Level:     entry.Level,
			Timestamp: entry.Timestamp,
			Source:    entry.Source,
		})
	}

	// 业务逻辑：记录操作日志，便于问题排查和性能监控
	// 实现方式：使用GoFrame日志记录成功获取的日志数量和节点ID
	// 注意事项：日志级别为Info，包含关键信息但不包含敏感数据
	g.Log().Infof(ctx, "获取节点日志列表成功: node_id=%s, total=%d", nodeID, len(list))

	// 业务逻辑：获取日志列表后，从缓存中删除日志列表，释放内存资源
	// 实现方式：调用日志管理器的ClearLogs()方法，传入节点ID
	// 注意事项：删除操作在返回响应之前执行，确保日志已被获取后再删除
	if err := logManager.ClearLogs(ctx, nodeID); err != nil {
		g.Log().Warningf(ctx, "删除节点日志失败: node_id=%s, error=%v", nodeID, err)
		// 删除失败不影响返回日志列表，继续返回已获取的日志
	} else {
		g.Log().Infof(ctx, "节点日志已从缓存删除: node_id=%s", nodeID)
	}

	// 业务逻辑：返回日志列表响应，包含日志列表和总数，供前端展示
	// 实现方式：构建包含List和Total字段的响应对象
	// 注意事项：即使列表为空也要返回响应对象，而不是nil
	return &v1.LogListRes{
		List:  list,
		Total: len(list),
	}, nil
}

// LogListByLevel 按级别获取节点的日志列表
//
// 业务逻辑：提供按级别过滤日志的查询功能，返回指定节点的指定级别的日志条目，用于按级别查看日志，
// 适用于日志监控界面和API接口，支持日志的级别过滤功能。
//
// 实现方式：从服务层获取日志管理器实例，调用GetLogsByLevel()方法获取节点的指定级别日志，
// 将日志实体对象转换为API响应格式的日志条目列表，返回包含总数和列表的响应对象。
//
// 注意事项：
//   - 如果节点不存在或没有匹配的日志，返回空列表和总数为0
//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
//   - 日志级别应该使用标准值（DEBUG、INFO、WARN、ERROR），大小写敏感
//
// 相关代码：
//   - internal/controller/log/log.go - 控制器调用此方法处理API请求
//   - internal/manager/log_result_manager.go - GetLogsByLevel() 方法实现日志查询
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 按级别获取日志列表的请求参数，包含节点ID和日志级别
//
// Returns:
//   - res: 日志列表响应，包含日志列表和总数
//   - err: 错误信息（如果有）
func (s *sLog) LogListByLevel(ctx context.Context, req *v1.LogListByLevelReq) (res *v1.LogListByLevelRes, err error) {
	nodeID := req.NodeID
	level := req.Level

	g.Log().Infof(ctx, "开始按级别获取节点日志列表: node_id=%s, level=%s", nodeID, level)

	// 业务逻辑：从服务层获取日志管理器实例，用于查询日志数据
	// 实现方式：调用service.GetLogResultManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	logManager := service.GetLogResultManager()

	// 业务逻辑：获取节点的指定级别的日志条目，支持日志的级别过滤
	// 实现方式：调用日志管理器的GetLogsByLevel()方法，传入节点ID和日志级别
	// 注意事项：返回的日志列表已按时间顺序排列，最早的在前面
	logEntries := logManager.GetLogsByLevel(ctx, nodeID, level)

	// 业务逻辑：将日志实体对象转换为API响应格式，确保API响应结构的一致性
	// 实现方式：遍历日志实体列表，提取需要的字段并构建响应对象
	// 注意事项：只提取API需要的字段，不暴露内部实现细节
	list := make([]v1.LogEntry, 0, len(logEntries))
	for _, entry := range logEntries {
		list = append(list, v1.LogEntry{
			Message:   entry.Message,
			Level:     entry.Level,
			Timestamp: entry.Timestamp,
			Source:    entry.Source,
		})
	}

	// 业务逻辑：记录操作日志，便于问题排查和性能监控
	// 实现方式：使用GoFrame日志记录成功获取的日志数量和节点ID、级别
	// 注意事项：日志级别为Info，包含关键信息但不包含敏感数据
	g.Log().Infof(ctx, "按级别获取节点日志列表成功: node_id=%s, level=%s, total=%d", nodeID, level, len(list))

	// 业务逻辑：返回日志列表响应，包含日志列表和总数，供前端展示
	// 实现方式：构建包含List和Total字段的响应对象
	// 注意事项：即使列表为空也要返回响应对象，而不是nil
	return &v1.LogListByLevelRes{
		List:  list,
		Total: len(list),
	}, nil
}

// LogListByTimeRange 按时间范围获取节点的日志列表
//
// 业务逻辑：提供按时间范围过滤日志的查询功能，返回指定节点的指定时间范围内的日志条目，用于查看特定时间段的日志，
// 适用于日志监控界面和API接口，支持日志的时间范围过滤功能。
//
// 实现方式：从服务层获取日志管理器实例，调用GetLogsByTimeRange()方法获取节点的指定时间范围日志，
// 将日志实体对象转换为API响应格式的日志条目列表，返回包含总数和列表的响应对象。
//
// 注意事项：
//   - 如果节点不存在或没有匹配的日志，返回空列表和总数为0
//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
//   - startTime和endTime都是毫秒时间戳，startTime应该小于endTime
//
// 相关代码：
//   - internal/controller/log/log.go - 控制器调用此方法处理API请求
//   - internal/manager/log_result_manager.go - GetLogsByTimeRange() 方法实现日志查询
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 按时间范围获取日志列表的请求参数，包含节点ID、开始时间和结束时间
//
// Returns:
//   - res: 日志列表响应，包含日志列表和总数
//   - err: 错误信息（如果有）
func (s *sLog) LogListByTimeRange(ctx context.Context, req *v1.LogListByTimeRangeReq) (res *v1.LogListByTimeRangeRes, err error) {
	nodeID := req.NodeID
	startTime := req.StartTime
	endTime := req.EndTime

	g.Log().Infof(ctx, "开始按时间范围获取节点日志列表: node_id=%s, start_time=%d, end_time=%d", nodeID, startTime, endTime)

	// 业务逻辑：验证时间范围的有效性，确保开始时间小于结束时间
	// 实现方式：比较startTime和endTime，如果startTime大于endTime，返回错误
	// 注意事项：时间范围无效时应该返回错误，而不是返回空列表
	if startTime > endTime {
		g.Log().Warningf(ctx, "时间范围无效: start_time=%d > end_time=%d", startTime, endTime)
		return nil, fmt.Errorf("开始时间必须小于等于结束时间")
	}

	// 业务逻辑：从服务层获取日志管理器实例，用于查询日志数据
	// 实现方式：调用service.GetLogResultManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	logManager := service.GetLogResultManager()

	// 业务逻辑：获取节点的指定时间范围内的日志条目，支持日志的时间范围过滤
	// 实现方式：调用日志管理器的GetLogsByTimeRange()方法，传入节点ID、开始时间和结束时间
	// 注意事项：返回的日志列表已按时间顺序排列，最早的在前面
	logEntries := logManager.GetLogsByTimeRange(ctx, nodeID, startTime, endTime)

	// 业务逻辑：将日志实体对象转换为API响应格式，确保API响应结构的一致性
	// 实现方式：遍历日志实体列表，提取需要的字段并构建响应对象
	// 注意事项：只提取API需要的字段，不暴露内部实现细节
	list := make([]v1.LogEntry, 0, len(logEntries))
	for _, entry := range logEntries {
		list = append(list, v1.LogEntry{
			Message:   entry.Message,
			Level:     entry.Level,
			Timestamp: entry.Timestamp,
			Source:    entry.Source,
		})
	}

	// 业务逻辑：记录操作日志，便于问题排查和性能监控
	// 实现方式：使用GoFrame日志记录成功获取的日志数量和节点ID、时间范围
	// 注意事项：日志级别为Info，包含关键信息但不包含敏感数据
	g.Log().Infof(ctx, "按时间范围获取节点日志列表成功: node_id=%s, start_time=%d, end_time=%d, total=%d", nodeID, startTime, endTime, len(list))

	// 业务逻辑：返回日志列表响应，包含日志列表和总数，供前端展示
	// 实现方式：构建包含List和Total字段的响应对象
	// 注意事项：即使列表为空也要返回响应对象，而不是nil
	return &v1.LogListByTimeRangeRes{
		List:  list,
		Total: len(list),
	}, nil
}

// LogClear 清空节点的日志
//
// 业务逻辑：提供日志清理功能，删除指定节点的所有日志，释放内存资源，用于日志重置和内存管理，
// 适用于日志管理界面和API接口，支持日志的清理功能。
//
// 实现方式：从服务层获取日志管理器实例，调用ClearLogs()方法清空节点的日志列表，
// 返回操作成功的响应对象，确认日志已成功清空。
//
// 注意事项：
//   - 清空后无法恢复日志，操作不可逆
//   - 如果节点不存在，操作不会报错，但不会产生任何效果
//   - 清空操作会立即生效，节点的日志列表将为空
//
// 相关代码：
//   - internal/controller/log/log.go - 控制器调用此方法处理API请求
//   - internal/manager/log_result_manager.go - ClearLogs() 方法实现日志清理
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 清空日志的请求参数，包含节点ID
//
// Returns:
//   - res: 清空日志的响应，包含操作结果消息
//   - err: 错误信息（如果有）
func (s *sLog) LogClear(ctx context.Context, req *v1.LogClearReq) (res *v1.LogClearRes, err error) {
	nodeID := req.NodeID

	g.Log().Infof(ctx, "开始清空节点日志: node_id=%s", nodeID)

	// 业务逻辑：从服务层获取日志管理器实例，用于清空日志数据
	// 实现方式：调用service.GetLogResultManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	logManager := service.GetLogResultManager()

	// 业务逻辑：清空节点的所有日志条目，释放内存资源
	// 实现方式：调用日志管理器的ClearLogs()方法，传入节点ID
	// 注意事项：清空操作不可逆，清空后无法恢复日志
	err = logManager.ClearLogs(ctx, nodeID)
	if err != nil {
		g.Log().Errorf(ctx, "清空节点日志失败: node_id=%s, error=%v", nodeID, err)
		return nil, err
	}

	// 业务逻辑：记录操作日志，便于问题排查和操作审计
	// 实现方式：使用GoFrame日志记录成功清空的节点ID
	// 注意事项：日志级别为Info，记录关键操作信息
	g.Log().Infof(ctx, "清空节点日志成功: node_id=%s", nodeID)

	// 业务逻辑：返回清空日志的响应，确认操作已成功完成
	// 实现方式：构建包含操作结果消息的响应对象
	// 注意事项：响应消息应该清晰明确，告知用户操作已成功完成
	return &v1.LogClearRes{
		Message: "日志已成功清空",
	}, nil
}

// LogEnable 开启/关闭节点的日志输出
//
// 业务逻辑：提供日志输出的动态控制功能，通过WebSocket向指定节点发送Logger控制消息，
// 控制客户端是否向服务器发送日志消息，实现日志传输的动态控制，减少不必要的网络流量，优化系统性能。
//
// 实现方式：从服务层获取节点管理器和WebSocket服务器实例，检查节点是否在线，
// 构建WSLoggerMessage消息并通过WebSocket服务器发送到节点，返回操作成功的响应对象。
//
// 注意事项：
//   - 节点必须在线，否则会返回错误
//   - enable为true表示开启日志输出，false表示关闭日志输出
//   - 消息通过WebSocket异步发送，客户端收到后会立即生效
//   - 如果节点不在线或发送失败，会返回错误
//
// 相关代码：
//   - internal/controller/log/log.go - 控制器调用此方法处理API请求
//   - internal/websocket/server.go - SendToNode() 方法发送WebSocket消息
//   - internal/model/entity/websocket.go - WSLoggerMessage 结构体定义
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 开启/关闭日志输出的请求参数，包含节点ID和enable标志
//
// Returns:
//   - res: 开启/关闭日志输出的响应，包含操作结果消息
//   - err: 错误信息（如果节点不在线、发送失败等）
func (s *sLog) LogEnable(ctx context.Context, req *v1.LogEnableReq) (res *v1.LogEnableRes, err error) {
	nodeID := req.NodeID
	enable := req.Enable

	g.Log().Infof(ctx, "开始开启/关闭节点日志输出: node_id=%s, enable=%v", nodeID, enable)

	// 业务逻辑：从服务层获取节点管理器实例，用于验证节点在线状态
	// 实现方式：调用service.GetNodeManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	nodeManager := service.GetNodeManager()

	// 业务逻辑：检查节点是否在线，确保Logger控制消息能够成功发送到节点
	// 实现方式：调用节点管理器的IsNodeOnline()方法检查节点状态
	// 注意事项：如果节点不在线，立即返回错误，避免后续无效操作
	if exists := nodeManager.IsNodeOnline(ctx, nodeID); !exists {
		g.Log().Errorf(ctx, "节点不在线: node_id=%s", nodeID)
		return nil, fmt.Errorf("节点不在线: node_id=%s", nodeID)
	} else {
		g.Log().Infof(ctx, "节点在线检查通过: node_id=%s", nodeID)
	}

	// 业务逻辑：从服务层获取WebSocket服务器实例，用于发送Logger控制消息到节点
	// 实现方式：调用service.GetWebSocketServer()获取全局单例实例
	// 注意事项：WebSocket连接在节点注册时建立，如果节点断开连接，发送会失败
	wsServer := service.GetWebSocketServer()

	// 业务逻辑：构建WebSocket Logger控制消息，封装enable标志以便节点识别和处理
	// 实现方式：创建WSLoggerMessage结构体，设置消息类型为Logger，包含enable标志
	// 注意事项：消息类型必须为consts.MsgTypeLogger，节点根据此类型路由到Logger处理器
	loggerMsg := entity.WSLoggerMessage{
		Type: consts.MsgTypeLogger, // 消息类型为Logger控制消息
		Data: entity.LoggerMessageData{
			Enable: enable, // 开启或关闭日志输出
		},
	}

	// 业务逻辑：通过WebSocket发送Logger控制消息到指定节点，实现日志输出的动态控制
	// 实现方式：调用WebSocket服务器的SendToNode()方法，根据节点ID查找连接并发送消息
	// 注意事项：如果节点断开连接或发送失败，返回错误并终止流程
	if err := wsServer.SendToNode(ctx, nodeID, loggerMsg); err != nil {
		g.Log().Errorf(ctx, "发送Logger控制消息失败: node_id=%s, enable=%v, error=%v", nodeID, enable, err)
		return nil, err
	}

	// 业务逻辑：根据enable标志构建操作结果消息，告知用户操作已成功完成
	// 实现方式：根据enable值选择不同的消息文本
	// 注意事项：消息应该清晰明确，告知用户操作已成功完成
	message := "日志输出已关闭"
	if enable {
		message = "日志输出已开启"
	}

	// 业务逻辑：记录操作日志，便于问题排查和操作审计
	// 实现方式：使用GoFrame日志记录成功发送的节点ID和enable标志
	// 注意事项：日志级别为Info，记录关键操作信息
	g.Log().Infof(ctx, "Logger控制消息已发送: node_id=%s, enable=%v", nodeID, enable)

	// 业务逻辑：返回开启/关闭日志输出的响应，确认操作已成功完成
	// 实现方式：构建包含操作结果消息的响应对象
	// 注意事项：响应消息应该清晰明确，告知用户操作已成功完成
	return &v1.LogEnableRes{
		Message: message,
	}, nil
}
