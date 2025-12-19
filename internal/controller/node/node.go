// Package node 实现了节点管理相关的控制器
// 控制器层负责接收HTTP请求，调用逻辑层处理业务，并返回响应
package node

import (
	"context"

	"node/api/node"
	v1 "node/api/node/v1"
	logic "node/internal/logic/node"

	"github.com/gogf/gf/v2/frame/g"
)

// ControllerV1 是节点控制器V1版本，实现了节点管理相关的API接口
// 该控制器负责处理节点相关的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的节点控制器V1实例
// 返回实现了INodeV1接口的控制器实例，用于处理节点管理的HTTP请求
func NewV1() node.INodeV1 {
	return &ControllerV1{}
}

// NodeList 处理获取节点列表的HTTP请求
// 接收HTTP请求，调用逻辑层获取节点列表（支持分页），并返回响应
// ctx: 请求上下文，包含请求信息和取消信号
// req: 获取节点列表的请求参数，包含分页信息（page和pageSize）
// 返回值: res是节点列表响应，包含分页信息和当前页的节点数据；err是错误信息（如果有）
func (c *ControllerV1) NodeList(ctx context.Context, req *v1.NodeListReq) (res *v1.NodeListRes, err error) {
	g.Log().Infof(ctx, "收到获取节点列表请求: page=%d, page_size=%d", req.Page, req.PageSize)
	return logic.New().NodeList(ctx, req)
}

// NodeDetailByName 处理通过节点名称获取节点详情的HTTP请求
// 接收HTTP请求，调用逻辑层根据节点名称获取节点详情，并返回响应
// ctx: 请求上下文，包含请求信息和取消信号
// req: 获取节点详情的请求参数，包含节点名称
// 返回值: res是节点详情响应，包含节点的详细信息；err是错误信息（如果有）
func (c *ControllerV1) NodeDetailByName(ctx context.Context, req *v1.NodeDetailByNameReq) (res *v1.NodeDetailByNameRes, err error) {
	g.Log().Infof(ctx, "收到通过节点名称获取节点详情请求: node_name=%s", req.NodeName)
	return logic.New().NodeDetailByName(ctx, req)
}