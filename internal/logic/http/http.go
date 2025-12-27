// Package http 实现了HTTP请求执行相关的业务逻辑
// 逻辑层负责处理具体的业务逻辑，包括验证节点、通过WebSocket发送HTTP请求、等待执行结果等
package http

import (
	"context"
	"fmt"
	"time"

	v1 "node/api/http/v1"
	"node/internal/consts"
	"node/internal/model/entity"
	"node/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sHTTP 是HTTP请求逻辑实现结构体
// 包含HTTP请求执行相关的所有业务逻辑方法
type sHTTP struct{}

// New 创建并返回一个新的HTTP请求逻辑实例
// 返回HTTP请求逻辑实现对象，用于处理HTTP请求执行相关的业务逻辑
func New() *sHTTP {
	return &sHTTP{}
}

// HTTP 在指定节点上执行HTTP请求
// 验证节点是否在线，通过WebSocket发送HTTP请求到节点，等待执行结果并返回
// ctx: 请求上下文，用于日志记录和请求取消
// req: 执行HTTP请求的请求参数，包含节点ID和HTTP请求信息（ID、URL、方法、请求头、请求体）
// 返回值: res是HTTP请求执行结果响应，包含请求执行结果；err是错误信息（如果有）
func (s *sHTTP) HTTP(ctx context.Context, req *v1.HTTPReq) (res *v1.HTTPRes, err error) {
	g.Log().Infof(ctx, "开始执行HTTP请求: node_id=%s, id=%s, type=%s", req.NodeID, req.ID, req.Type)

	// 从服务层获取节点管理器实例
	nodeManager := service.GetNodeManager()

	// 检查节点是否在线，如果不在线则返回错误
	if exists := nodeManager.IsNodeOnline(ctx, req.NodeID); !exists {
		g.Log().Errorf(ctx, "节点不在线: node_id=%s", req.NodeID)
		return nil, fmt.Errorf("节点不在线: node_id=%s", req.NodeID)
	} else {
		g.Log().Infof(ctx, "节点在线检查通过: node_id=%s", req.NodeID)
	}

	// 从服务层获取WebSocket服务器实例
	wsServer := service.GetWebSocketServer()

	// 构建WebSocket HTTP请求消息，包含消息类型和HTTP请求数据
	httpMsg := entity.WSHTTPMessage{
		Type: consts.MsgTypeHttp, // 消息类型为HTTP请求消息
		Data: entity.HTTPCommand{
			Type: req.Type, // HTTP请求类型
			ID:   req.ID,   // HTTP请求ID
			Data: req.Data, // HTTP请求数据
		},
	}

	// 通过WebSocket发送HTTP请求消息到指定节点
	if err := wsServer.SendToNode(ctx, req.NodeID, httpMsg); err != nil {
		g.Log().Errorf(ctx, "发送HTTP请求失败: node_id=%s, error=%v", req.NodeID, err)
		return nil, err
	}

	// 记录日志，记录成功发送的HTTP请求信息
	g.Log().Infof(ctx, "HTTP请求已发送: node_id=%s, id=%s, type=%s", req.NodeID, req.ID, req.Type)

	// 从服务层获取HTTP结果管理器实例
	httpResultManager := service.GetHTTPResultManager()
	// 设置超时时间（默认30秒）
	timeout := 30 * time.Second
	g.Log().Infof(ctx, "开始等待HTTP请求执行结果: node_id=%s, id=%s, timeout=%v", req.NodeID, req.ID, timeout)

	// 等待HTTP请求执行结果，如果超时则返回错误
	result, err := httpResultManager.WaitResult(ctx, req.ID, timeout)

	if err != nil {
		// 等待结果失败（可能是超时或节点断开连接）
		g.Log().Warningf(ctx, "等待HTTP执行结果失败: node_id=%s, id=%s, error=%v", req.NodeID, req.ID, err)
		return nil, err
	}

	// 成功获取执行结果，返回响应
	g.Log().Infof(ctx, "HTTP请求执行完成: node_id=%s, id=%s, success=%v", req.NodeID, req.ID, result.Success)

	return &v1.HTTPRes{HTTPResult: *result}, nil
}
