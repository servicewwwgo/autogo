// Package manager 提供了各种管理器实现，用于管理节点、标签页、指令结果和CDP结果
//
// 业务逻辑：统一管理应用程序中的各种资源状态（节点、指令结果、CDP结果、HTTP结果、日志结果），
// 实现HTTP服务器和WebSocket服务器之间的异步通信，支持结果的存储、查询和超时等待机制。
//
// 实现方式：使用内存缓存（gcache）存储结果数据，使用通道（channel）实现异步通知机制，
// 使用读写锁（gmutex.RWMutex）保护并发访问，通过TTL机制自动管理数据过期。
//
// 注意事项：
//   - 所有数据存储在内存中，应用重启后数据会丢失
//   - 使用读写锁确保并发安全，读操作使用RLock，写操作使用Lock
//   - 每个节点的日志存储为一个列表，列表的每个元素都是一条日志条目
//   - 日志列表按时间顺序添加，支持按时间查询和过滤
//
// 相关代码：
//   - internal/service/manager.go - 全局服务管理，初始化所有管理器实例
//   - internal/websocket/server.go - WebSocket服务器通过管理器添加日志
//   - internal/logic/log/log.go - 日志相关的业务逻辑
package manager

import (
	"context"
	"time"

	"autogo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gmutex"
)

const (
	// logDefaultTTL 是日志的默认过期时间（30分钟）
	logDefaultTTL = 30 * time.Minute
	// maxLogEntriesPerNode 是每个节点最多保存的日志条数（10000条）
	maxLogEntriesPerNode = 10000
)

// LogResultManager 是日志结果管理器，负责管理所有节点的日志信息
//
// 业务逻辑：管理系统中所有浏览器节点的日志信息，支持日志的添加、查询和清理，
// 每个节点的日志存储为一个列表，列表的每个元素都是一条日志条目，按时间顺序添加，
// 通过TTL机制自动管理日志过期，防止内存溢出。
//
// 实现方式：使用内存缓存（gcache）存储日志列表，每个节点ID对应一个日志条目列表，
// 使用读写锁保护并发访问，通过TTL（默认30分钟）自动管理日志过期。
// 当日志数量超过maxLogEntriesPerNode时，自动删除最旧的日志条目。
//
// 注意事项：
//   - 每个节点ID对应一个日志列表，新日志会追加到列表末尾
//   - 日志列表按时间顺序排列，最早的在前面，最新的在后面
//   - 当日志数量超过maxLogEntriesPerNode时，会自动删除最旧的日志
//   - 节点超过TTL未更新会被视为离线并自动清理日志
//   - 所有数据存储在内存中，应用重启后数据会丢失
//   - 使用读写锁确保并发安全，读操作使用RLock，写操作使用Lock
//
// 相关代码：
//   - internal/service/manager.go - GetLogResultManager() 获取管理器实例
//   - internal/websocket/server.go - WebSocket服务器通过 AddLog() 添加日志
//   - internal/logic/log/log.go - 日志相关的业务逻辑
type LogResultManager struct {
	// logs 存储节点ID到日志列表及过期时间的映射
	// key: 节点ID，value: []*entity.LogEntry（日志条目列表）
	logs *gcache.Cache
	// rwmu 是读写锁，用于保护并发访问
	rwmu gmutex.RWMutex
}

// NewLogResultManager 创建并返回一个新的日志结果管理器实例
//
// 业务逻辑：初始化日志结果管理器，为日志存储和查询功能做准备，确保管理器在应用启动时即可使用，
// 支持浏览器节点的日志管理和状态查询。
//
// 实现方式：创建空的内存缓存实例，返回的实例可以立即使用，无需额外配置。
// 使用内存存储模式，无需从外部存储恢复数据。
//
// 注意事项：
//   - 所有数据存储在内存中，应用重启后数据会丢失
//   - 返回的实例是线程安全的，可以并发使用
//   - 日志数据通过TTL自动管理过期，无需手动清理
//
// 相关代码：
//   - internal/service/manager.go - InitManagers() 函数调用此构造函数
//
// Returns:
//   - *LogResultManager: 新的日志结果管理器实例
func NewLogResultManager(ctx context.Context) *LogResultManager {
	lrm := &LogResultManager{
		logs: gcache.New(),
	}

	g.Log().Info(ctx, "日志结果管理器已初始化（内存存储模式）")
	return lrm
}

// AddLog 添加日志条目到指定节点
//
// 业务逻辑：当节点发送日志消息时，调用此方法将日志条目添加到对应节点的日志列表中，
// 支持日志的实时收集和存储，便于后续查询和分析。
//
// 实现方式：使用写锁保护并发访问，从内存缓存中获取或创建节点的日志列表，
// 将新的日志条目追加到列表末尾，如果日志数量超过maxLogEntriesPerNode，删除最旧的日志条目，
// 更新节点的TTL为30分钟，确保活跃节点的日志不会过期。
//
// 注意事项：
//   - 如果节点不存在，会自动创建新的日志列表
//   - 日志条目按时间顺序添加到列表末尾
//   - 当日志数量超过maxLogEntriesPerNode时，会自动删除最旧的日志
//   - TTL为30分钟，节点需要定期发送日志来保持日志列表不过期
//   - 使用写锁确保并发安全，但会阻塞其他读写操作
//
// 相关代码：
//   - internal/websocket/server.go - WebSocket服务器处理日志消息时调用此方法
//
// Args:
//   - nodeID: 节点的唯一标识符
//   - logEntry: 日志条目，包含消息、级别、时间戳和来源等信息
//
// Returns:
//   - error: 如果操作失败则返回错误，成功则返回nil
func (lrm *LogResultManager) AddLog(ctx context.Context, nodeID string, logEntry *entity.LogEntry) error {
	lrm.rwmu.Lock()
	defer lrm.rwmu.Unlock()

	// 获取或创建节点的日志列表
	var logList []*entity.LogEntry
	entry, err := lrm.logs.Get(ctx, nodeID)
	if err != nil || entry == nil {
		// 节点不存在，创建新的日志列表
		logList = make([]*entity.LogEntry, 0, 100)
	} else {
		// 节点存在，获取现有的日志列表
		if list, ok := entry.Val().([]*entity.LogEntry); ok {
			logList = list
		} else {
			// 类型不匹配，创建新的日志列表
			logList = make([]*entity.LogEntry, 0, 100)
		}
	}

	// 将新日志条目追加到列表末尾
	logList = append(logList, logEntry)

	// 如果日志数量超过限制，删除最旧的日志
	if len(logList) > maxLogEntriesPerNode {
		// 删除最旧的日志（列表开头的元素）
		logList = logList[len(logList)-maxLogEntriesPerNode:]
		g.Log().Warningf(ctx, "节点日志数量超过限制，已删除最旧的日志: node_id=%s, max_entries=%d", nodeID, maxLogEntriesPerNode)
	}

	// 更新节点的日志列表，设置TTL为30分钟
	lrm.logs.Set(ctx, nodeID, logList, logDefaultTTL)

	g.Log().Debugf(ctx, "日志已添加: node_id=%s, level=%s, message=%s", nodeID, logEntry.Level, logEntry.Message)
	return nil
}

// GetLogs 获取指定节点的所有日志条目
//
// 业务逻辑：提供日志查询接口，允许调用方根据节点ID查询该节点的所有日志条目，
// 用于日志查看、问题排查和系统监控等场景。
//
// 实现方式：使用读锁保护并发访问，从内存缓存中查询日志列表，如果存在则进行类型断言并返回，
// 如果不存在或类型不匹配则返回空列表，不会删除日志数据。
//
// 注意事项：
//   - 此方法不会删除日志，日志仍然保留在缓存中，可以多次查询
//   - 使用读锁，不会阻塞其他读操作，但会阻塞写操作
//   - 如果节点已过期，会返回空列表
//   - 类型断言失败时返回空列表，不会panic
//   - 返回的日志列表按时间顺序排列，最早的在前面，最新的在后面
//
// 相关代码：
//   - internal/logic/log/log.go - 日志查询逻辑调用此方法
//
// Args:
//   - nodeID: 要查询的节点的唯一标识符
//
// Returns:
//   - []*entity.LogEntry: 日志条目列表（如果存在），否则返回空列表
func (lrm *LogResultManager) GetLogs(ctx context.Context, nodeID string) []*entity.LogEntry {
	lrm.rwmu.RLock()
	defer lrm.rwmu.RUnlock()

	entry, err := lrm.logs.Get(ctx, nodeID)
	if err != nil || entry == nil {
		return []*entity.LogEntry{}
	}

	if logList, ok := entry.Val().([]*entity.LogEntry); ok {
		g.Log().Debugf(ctx, "从内存获取节点日志成功: node_id=%s, count=%d", nodeID, len(logList))
		return logList
	}

	g.Log().Warningf(ctx, "从内存获取节点日志失败: node_id=%s, 类型不匹配", nodeID)
	return []*entity.LogEntry{}
}

// GetLogsByLevel 获取指定节点的指定级别的日志条目
//
// 业务逻辑：提供按级别过滤日志的查询接口，允许调用方根据节点ID和日志级别查询日志，
// 用于按级别查看日志、问题排查和系统监控等场景。
//
// 实现方式：调用GetLogs()获取节点的所有日志，然后遍历日志列表，筛选出指定级别的日志条目。
//
// 注意事项：
//   - 此方法不会删除日志，日志仍然保留在缓存中
//   - 如果节点不存在或已过期，会返回空列表
//   - 日志级别应该使用标准值（DEBUG、INFO、WARN、ERROR），大小写敏感
//   - 返回的日志列表按时间顺序排列，最早的在前面，最新的在后面
//
// 相关代码：
//   - internal/logic/log/log.go - 日志查询逻辑调用此方法
//
// Args:
//   - nodeID: 要查询的节点的唯一标识符
//   - level: 日志级别（DEBUG、INFO、WARN、ERROR）
//
// Returns:
//   - []*entity.LogEntry: 指定级别的日志条目列表
func (lrm *LogResultManager) GetLogsByLevel(ctx context.Context, nodeID string, level string) []*entity.LogEntry {
	allLogs := lrm.GetLogs(ctx, nodeID)
	filteredLogs := make([]*entity.LogEntry, 0)

	for _, logEntry := range allLogs {
		if logEntry.Level == level {
			filteredLogs = append(filteredLogs, logEntry)
		}
	}

	g.Log().Debugf(ctx, "从内存获取节点日志（按级别）: node_id=%s, level=%s, count=%d", nodeID, level, len(filteredLogs))
	return filteredLogs
}

// GetLogsByTimeRange 获取指定节点在指定时间范围内的日志条目
//
// 业务逻辑：提供按时间范围过滤日志的查询接口，允许调用方根据节点ID和时间范围查询日志，
// 用于查看特定时间段的日志、问题排查和系统监控等场景。
//
// 实现方式：调用GetLogs()获取节点的所有日志，然后遍历日志列表，筛选出时间戳在指定范围内的日志条目。
//
// 注意事项：
//   - 此方法不会删除日志，日志仍然保留在缓存中
//   - 如果节点不存在或已过期，会返回空列表
//   - startTime和endTime都是毫秒时间戳，startTime应该小于endTime
//   - 返回的日志列表按时间顺序排列，最早的在前面，最新的在后面
//
// 相关代码：
//   - internal/logic/log/log.go - 日志查询逻辑调用此方法
//
// Args:
//   - nodeID: 要查询的节点的唯一标识符
//   - startTime: 开始时间戳（毫秒），包含此时间点
//   - endTime: 结束时间戳（毫秒），包含此时间点
//
// Returns:
//   - []*entity.LogEntry: 时间范围内的日志条目列表
func (lrm *LogResultManager) GetLogsByTimeRange(ctx context.Context, nodeID string, startTime int64, endTime int64) []*entity.LogEntry {
	allLogs := lrm.GetLogs(ctx, nodeID)
	filteredLogs := make([]*entity.LogEntry, 0)

	for _, logEntry := range allLogs {
		if logEntry.Timestamp >= startTime && logEntry.Timestamp <= endTime {
			filteredLogs = append(filteredLogs, logEntry)
		}
	}

	g.Log().Debugf(ctx, "从内存获取节点日志（按时间范围）: node_id=%s, start=%d, end=%d, count=%d", nodeID, startTime, endTime, len(filteredLogs))
	return filteredLogs
}

// ClearLogs 清空指定节点的所有日志
//
// 业务逻辑：清理指定节点的日志数据，释放内存资源，用于节点日志重置、内存清理等场景。
//
// 实现方式：使用写锁保护并发访问，从内存缓存中删除节点的日志列表。
//
// 注意事项：
//   - 清空后无法恢复日志，操作不可逆
//   - 如果节点不存在，操作不会报错
//   - 清空后新的日志仍会正常收集
//   - 使用写锁，会阻塞其他读写操作
//
// 相关代码：
//   - internal/logic/log/log.go - 日志清理逻辑调用此方法
//
// Args:
//   - nodeID: 要清空日志的节点的唯一标识符
func (lrm *LogResultManager) ClearLogs(ctx context.Context, nodeID string) error {
	lrm.rwmu.Lock()
	defer lrm.rwmu.Unlock()

	_, err := lrm.logs.Remove(ctx, nodeID)
	if err != nil {
		g.Log().Warningf(ctx, "清空节点日志失败: node_id=%s, error=%v", nodeID, err)
		return err
	}

	g.Log().Infof(ctx, "节点日志已清空: node_id=%s", nodeID)
	return nil
}

// RemoveNode 移除指定ID的节点的所有日志
//
// 业务逻辑：当节点断开连接或需要手动移除节点日志时，调用此方法清理节点日志数据，
// 释放内存资源，确保系统状态的一致性。
//
// 实现方式：使用写锁保护并发访问，从内存缓存中删除节点的日志列表。
//
// 注意事项：
//   - 如果节点不存在，会返回错误
//   - 删除节点日志后，GetLogs()会返回空列表
//   - 使用写锁，会阻塞其他读写操作
//
// 相关代码：
//   - internal/websocket/server.go - WebSocket服务器处理节点断开连接时调用此方法
//
// Args:
//   - nodeID: 要移除日志的节点的唯一标识符
//
// Returns:
//   - error: 如果操作失败则返回错误，成功则返回nil
func (lrm *LogResultManager) RemoveNode(ctx context.Context, nodeID string) error {
	return lrm.ClearLogs(ctx, nodeID)
}

// UpdateNodeTTL 更新节点的日志过期时间
//
// 业务逻辑：当节点发送心跳消息时调用此方法，延长节点日志在内存中的过期时间，
// 保持节点日志在线状态，实现节点的存活检测机制，自动清理长时间未发送心跳的离线节点的日志。
//
// 实现方式：使用写锁保护并发访问，先检查节点日志是否存在，如果存在则调用UpdateExpire()方法
// 更新节点的过期时间为30分钟，如果节点不存在则返回错误。
//
// 注意事项：
//   - 节点需要定期发送心跳（建议间隔小于30分钟），否则日志会被视为离线并自动清理
//   - 如果节点不存在，会返回错误
//   - 使用写锁，会阻塞其他读写操作
//   - TTL更新为30分钟，从当前时间开始计算
//
// 相关代码：
//   - internal/websocket/server.go - WebSocket服务器处理节点心跳消息时调用此方法
//   - AddLog() - 添加日志时设置初始TTL
//
// Args:
//   - nodeID: 节点的唯一标识符
//
// Returns:
//   - error: 如果操作失败则返回错误，成功则返回nil
func (lrm *LogResultManager) UpdateNodeTTL(ctx context.Context, nodeID string) error {
	lrm.rwmu.Lock()
	defer lrm.rwmu.Unlock()

	if _, err := lrm.logs.Get(ctx, nodeID); err != nil {
		return err
	}

	lrm.logs.UpdateExpire(ctx, nodeID, logDefaultTTL)

	g.Log().Debugf(ctx, "节点日志TTL已更新: node_id=%s", nodeID)
	return nil
}

// IsNodeExists 检查指定ID的节点是否有日志
//
// 业务逻辑：提供节点日志存在性检查接口，用于验证节点是否有日志、判断节点是否已断开连接等场景，
// 通过检查节点日志是否存在且未过期来判断节点是否有日志，简化节点状态判断逻辑。
//
// 实现方式：调用GetLogs()方法查询节点日志是否存在，如果存在则说明节点有日志，如果不存在则说明节点没有日志。
// 节点过期会被自动清理，因此GetLogs()返回空列表时表示节点没有日志。
//
// 注意事项：
//   - 节点超过TTL未更新会被视为离线，此方法会返回false
//   - 此方法不会修改日志数据，只是查询操作
//   - 如果节点不存在，返回false
//
// 相关代码：
//   - internal/logic/log/log.go - 日志状态检查逻辑调用此方法
//   - GetLogs() - 查询节点日志
//
// Args:
//   - nodeID: 要检查的节点的唯一标识符
//
// Returns:
//   - bool: true 表示节点有日志，false 表示节点没有日志
func (lrm *LogResultManager) IsNodeExists(ctx context.Context, nodeID string) bool {
	logs := lrm.GetLogs(ctx, nodeID)
	return len(logs) > 0
}
