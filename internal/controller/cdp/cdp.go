// Package cdp 实现了Chrome DevTools Protocol (CDP) 命令执行相关的控制器
// 控制器层负责接收HTTP请求，调用逻辑层处理业务，并返回响应
package cdp

import (
	"context"

	"node/api/cdp"
	v1 "node/api/cdp/v1"
	logic "node/internal/logic/cdp"

	"github.com/gogf/gf/v2/frame/g"
)

// ControllerV1 是CDP命令控制器V1版本，实现了CDP命令执行相关的API接口
// 该控制器负责处理CDP命令执行的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的CDP命令控制器V1实例
// 返回实现了ICDPV1接口的控制器实例，用于处理CDP命令执行的HTTP请求
func NewV1() cdp.ICDPV1 {
	return &ControllerV1{}
}

// CDP 处理执行CDP命令的HTTP请求
// 接收HTTP请求，调用逻辑层在指定节点上执行CDP命令，并返回执行结果
// ctx: 请求上下文，包含请求信息和取消信号
// req: 执行CDP命令的请求参数，包含节点ID和CDP命令信息
// 返回值: res是CDP命令执行结果响应，包含命令执行结果；err是错误信息（如果有）
func (c *ControllerV1) CDP(ctx context.Context, req *v1.CDPReq) (res *v1.CDPRes, err error) {
	g.Log().Infof(ctx, "收到执行CDP命令请求: node_id=%s, type=%s, id=%s", req.NodeID, req.Type, req.ID)
	res, err = logic.New().CDP(ctx, req)
	if err != nil {
		g.Log().Errorf(ctx, "执行CDP命令失败: node_id=%s, id=%s, error=%v", req.NodeID, req.ID, err)
	} else {
		g.Log().Infof(ctx, "执行CDP命令成功: node_id=%s, id=%s, success=%v", req.NodeID, req.ID, res.Success)
	}
	return res, err
}
