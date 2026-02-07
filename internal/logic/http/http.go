// Package http 实现了HTTP请求执行相关的业务逻辑
//
// 业务逻辑：提供HTTP请求执行功能，允许通过HTTP API在远程节点上执行HTTP请求，
// 实现代理HTTP请求功能，支持在节点环境中发起HTTP请求并返回响应，满足爬虫和API测试需求。
//
// 实现方式：使用GoFrame框架的分层架构，逻辑层调用服务层获取节点管理器和WebSocket服务器，
// 通过WebSocket异步发送HTTP请求到节点，使用结果管理器等待执行结果，实现HTTP请求与WebSocket响应的异步通信。
//
// 注意事项：
//   - 节点必须在线才能执行HTTP请求，否则返回错误
//   - HTTP请求执行结果通过异步机制返回，默认超时时间为5分钟
//   - 结果是一次性消费的，获取后会被删除
//   - 如果节点断开连接，等待结果会超时
//
// 相关代码：
//   - internal/controller/http/http_v1.go - 控制器层调用逻辑层方法
//   - internal/service/manager.go - 服务层提供管理器实例
//   - internal/manager/http_result_manager.go - HTTP结果管理器实现
//   - internal/websocket/server.go - WebSocket服务器处理HTTP请求
package http

import (
	"context"
	"fmt"
	"time"

	v1 "autogo/api/http/v1"
	"autogo/internal/consts"
	"autogo/internal/model/entity"
	"autogo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sHTTP 是HTTP请求逻辑实现结构体
//
// 业务逻辑：封装HTTP请求执行相关的所有业务逻辑方法，提供HTTP请求执行功能
//
// 实现方式：使用空结构体实现，所有方法都是值接收者，无需维护状态
//
// 注意事项：
//   - 结构体不包含任何字段，所有方法都是无状态的
//   - 通过New()函数创建实例，符合GoFrame框架的规范
type sHTTP struct{}

// New 创建并返回一个新的HTTP请求逻辑实例
//
// 业务逻辑：创建HTTP请求逻辑层的实例，供控制器层调用，实现依赖注入和实例管理
//
// 实现方式：返回sHTTP结构体的新实例
//
// 注意事项：
//   - 返回的实例是线程安全的，可以并发使用
//   - 每次调用都返回新实例，但实例之间没有区别
//
// Returns:
//   - *sHTTP: HTTP请求逻辑实现对象，用于处理HTTP请求执行相关的业务逻辑
func New() *sHTTP {
	return &sHTTP{}
}

// HTTP 在指定节点上执行HTTP请求
//
// 业务逻辑：在远程节点上执行HTTP请求，实现代理HTTP请求功能，支持在节点环境中发起HTTP请求并返回响应，
// 满足爬虫、API测试、数据采集等场景的需求，可以模拟不同IP、User-Agent等请求特征。
//
// 实现方式：首先验证节点是否在线，然后通过WebSocket异步发送HTTP请求到节点，
// 使用HTTP结果管理器等待执行结果（默认超时5分钟），实现HTTP请求与WebSocket响应的异步通信机制。
//
// 注意事项：
//   - 节点必须在线，否则返回"节点不在线"错误
//   - HTTP请求通过WebSocket异步发送，不阻塞HTTP请求
//   - 等待结果时如果超时（5分钟）或节点断开连接，会返回错误
//   - 结果是一次性消费的，获取后会被删除
//   - 请求ID必须唯一，用于标识和匹配执行结果
//   - 节点环境中的HTTP请求可能受到网络限制或代理设置影响
//
// 相关代码：
//   - internal/controller/http/http_v1.go - 控制器调用此方法处理API请求
//   - internal/manager/http_result_manager.go - WaitResult() 方法实现结果等待
//   - internal/websocket/server.go - SendToNode() 方法发送WebSocket消息
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 执行HTTP请求的请求参数，包含节点ID和HTTP请求信息（类型、ID、数据）
//
// Returns:
//   - res: HTTP请求执行结果响应，包含请求执行结果（状态码、响应头、响应体等）
//   - err: 错误信息（如果节点不在线、发送失败、等待超时等）
func (s *sHTTP) HTTP(ctx context.Context, req *v1.HTTPReq) (res *v1.HTTPRes, err error) {
	g.Log().Infof(ctx, "开始执行HTTP请求: node_id=%s, type=%s, id=%s", req.NodeID, req.Type, req.ID)

	// 业务逻辑：从服务层获取节点管理器实例，用于验证节点在线状态
	// 实现方式：调用service.GetNodeManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	nodeManager := service.GetNodeManager()

	// 业务逻辑：检查节点是否在线，确保HTTP请求能够成功发送到节点
	// 实现方式：调用节点管理器的IsNodeOnline()方法检查节点状态
	// 注意事项：如果节点不在线，立即返回错误，避免后续无效操作
	if exists := nodeManager.IsNodeOnline(ctx, req.NodeID); !exists {
		g.Log().Errorf(ctx, "节点不在线: node_id=%s", req.NodeID)
		return nil, fmt.Errorf("节点不在线: node_id=%s", req.NodeID)
	} else {
		g.Log().Infof(ctx, "节点在线检查通过: node_id=%s", req.NodeID)
	}

	// 业务逻辑：从服务层获取WebSocket服务器实例，用于发送HTTP请求到节点
	// 实现方式：调用service.GetWebSocketServer()获取全局单例实例
	// 注意事项：WebSocket连接在节点注册时建立，如果节点断开连接，发送会失败
	wsServer := service.GetWebSocketServer()

	// 业务逻辑：构建WebSocket HTTP请求消息，封装HTTP请求数据以便节点识别和处理
	// 实现方式：创建WSHTTPMessage结构体，设置消息类型为HTTP，包含HTTP请求的完整信息
	// 注意事项：消息类型必须为consts.MsgTypeHTTP，节点根据此类型路由到HTTP处理器
	httpMsg := entity.WSHTTPMessage{
		Type: consts.MsgTypeHTTP, // 消息类型为HTTP请求消息
		Data: req.HttpMessage,    // HTTP请求数据（包含URL、方法、请求头、请求体等）
	}

	// 业务逻辑：通过WebSocket发送HTTP请求消息到指定节点，实现异步请求下发
	// 实现方式：调用WebSocket服务器的SendToNode()方法，根据节点ID查找连接并发送消息
	// 注意事项：如果节点断开连接或发送失败，返回错误并终止流程
	if err := wsServer.SendToNode(ctx, req.NodeID, httpMsg); err != nil {
		g.Log().Errorf(ctx, "发送HTTP请求失败: node_id=%s, error=%v", req.NodeID, err)
		return nil, err
	}

	g.Log().Infof(ctx, "HTTP请求已发送: node_id=%s, type=%s, id=%s", req.NodeID, req.Type, req.ID)

	// 业务逻辑：从服务层获取HTTP结果管理器实例，用于等待请求执行结果
	// 实现方式：调用service.GetHttpResultManager()获取全局单例实例
	// 注意事项：结果管理器负责管理HTTP请求与WebSocket响应之间的异步通信
	httpResultManager := service.GetHttpResultManager()
	// 业务逻辑：设置超时时间，避免HTTP请求无限期等待，提升系统稳定性
	// 实现方式：设置默认超时时间为5分钟（300秒）
	// 注意事项：超时时间应该根据HTTP请求的复杂度调整，简单请求可以缩短超时时间
	timeout := 300 * time.Second

	g.Log().Infof(ctx, "开始等待HTTP请求执行结果: node_id=%s, id=%s, timeout=%v", req.NodeID, req.ID, timeout)

	// 业务逻辑：等待HTTP请求执行结果，实现HTTP请求与WebSocket响应的异步通信
	// 实现方式：调用结果管理器的WaitResult()方法，使用通道机制等待结果或超时
	// 注意事项：如果超时或节点断开连接，会返回错误；结果是一次性消费的
	result, err := httpResultManager.WaitResult(ctx, req.ID, timeout)

	if err != nil {
		// 业务逻辑：处理等待结果失败的情况，记录警告日志并返回错误
		// 实现方式：等待结果失败可能是超时或节点断开连接，返回错误给调用方
		// 注意事项：错误信息包含失败原因，调用方可以根据错误类型进行重试或提示用户
		g.Log().Warningf(ctx, "等待HTTP执行结果失败: node_id=%s, id=%s, error=%v", req.NodeID, req.ID, err)
		return nil, err
	}

	g.Log().Infof(ctx, "HTTP请求执行完成: node_id=%s, id=%s, success=%v", req.NodeID, req.ID, result.Success)

	// 业务逻辑：返回HTTP请求执行结果响应，包含执行结果供调用方使用
	// 实现方式：构建HTTPRes响应对象，包含HttpResult结果数据
	// 注意事项：响应格式符合API规范，包含Success、StatusCode、Headers、Body等字段
	return &v1.HTTPRes{
		HttpResult: *result,
	}, nil
}
