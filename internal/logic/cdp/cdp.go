// Package cdp 实现了Chrome DevTools Protocol (CDP) 命令执行相关的业务逻辑
// 逻辑层负责处理具体的业务逻辑，包括验证节点、通过WebSocket发送CDP命令、等待执行结果等
package cdp

import (
	"context"
	"fmt"
	"time"

	v1 "autogo/api/cdp/v1"
	"autogo/internal/consts"
	"autogo/internal/model/entity"
	"autogo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sCDP 是CDP命令逻辑实现结构体
// 包含CDP命令执行相关的所有业务逻辑方法
type sCDP struct{}

// New 创建并返回一个新的CDP命令逻辑实例
// 返回CDP命令逻辑实现对象，用于处理CDP命令执行相关的业务逻辑
func New() *sCDP {
	return &sCDP{}
}

// CDP 在指定节点上执行CDP命令
// 验证节点是否在线，通过WebSocket发送CDP命令到节点，等待执行结果并返回
// ctx: 请求上下文，用于日志记录和请求取消
// req: 执行CDP命令的请求参数，包含节点ID和CDP命令信息（类型、ID、数据）
// 返回值: res是CDP命令执行结果响应，包含命令执行结果；err是错误信息（如果有）
func (s *sCDP) CDP(ctx context.Context, req *v1.CDPReq) (res *v1.CDPRes, err error) {
	g.Log().Infof(ctx, "开始执行CDP命令: node_id=%s, type=%s, id=%s", req.NodeID, req.Type, req.ID)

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

	// 构建WebSocket CDP命令消息，包含消息类型和CDP命令数据
	cdpMsg := entity.WSCDPMessage{
		Type: consts.MsgTypeCDP, // 消息类型为CDP命令消息
		Data: entity.CDPCommand{
			Type: req.Type, // CDP命令类型
			ID:   req.ID,   // CDP命令ID
			Data: req.Data, // CDP命令数据
		},
	}

	// 通过WebSocket发送CDP命令消息到指定节点
	if err := wsServer.SendToNode(ctx, req.NodeID, cdpMsg); err != nil {
		g.Log().Errorf(ctx, "发送CDP命令失败: node_id=%s, error=%v", req.NodeID, err)
		return nil, err
	}

	// 记录日志，记录成功发送的CDP命令信息
	g.Log().Infof(ctx, "CDP命令已发送: node_id=%s, type=%s, id=%s", req.NodeID, req.Type, req.ID)

	// 从服务层获取CDP结果管理器实例
	cdpResultManager := service.GetCDPResultManager()
	// 设置超时时间（默认5分钟）
	timeout := 300 * time.Second

	g.Log().Infof(ctx, "开始等待CDP命令执行结果: node_id=%s, id=%s, timeout=%v", req.NodeID, req.ID, timeout)

	// 等待CDP命令执行结果，如果超时则返回错误
	result, err := cdpResultManager.WaitResult(ctx, req.ID, timeout)

	if err != nil {
		// 等待结果失败（可能是超时或节点断开连接）
		g.Log().Warningf(ctx, "等待CDP执行结果失败: node_id=%s, id=%s, error=%v", req.NodeID, req.ID, err)
		return nil, err
	}

	// 成功获取执行结果，返回响应
	g.Log().Infof(ctx, "CDP命令执行完成: node_id=%s, id=%s, success=%v", req.NodeID, req.ID, result.Success)

	return &v1.CDPRes{
		CDPResult: *result,
	}, nil
}
