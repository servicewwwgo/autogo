// Package http 实现了HTTP请求执行相关的控制器
// 控制器层负责接收HTTP请求，调用逻辑层处理业务，并返回响应
package http

import (
	"context"

	"node/api/http"
	v1 "node/api/http/v1"
	logic "node/internal/logic/http"

	"github.com/gogf/gf/v2/frame/g"
)

// ControllerV1 是HTTP请求控制器V1版本，实现了HTTP请求执行相关的API接口
// 该控制器负责处理HTTP请求执行的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的HTTP请求控制器V1实例
// 返回实现了IHTTPV1接口的控制器实例，用于处理HTTP请求执行的HTTP请求
func NewV1() http.IHTTPV1 {
	return &ControllerV1{}
}

// HTTP 处理执行HTTP请求的HTTP请求
// 接收HTTP请求，调用逻辑层在指定节点上执行HTTP请求，并返回执行结果
// ctx: 请求上下文，包含请求信息和取消信号
// req: 执行HTTP请求的请求参数，包含节点ID和HTTP请求信息
// 返回值: res是HTTP请求执行结果响应，包含请求执行结果；err是错误信息（如果有）
func (c *ControllerV1) HTTP(ctx context.Context, req *v1.HTTPReq) (res *v1.HTTPRes, err error) {
	g.Log().Infof(ctx, "收到执行HTTP请求请求: node_id=%s, id=%s, type=%s", req.NodeID, req.ID, req.Type)
	return logic.New().HTTP(ctx, req)
}
