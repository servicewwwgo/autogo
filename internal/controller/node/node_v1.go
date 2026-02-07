package node

import (
	v1 "autogo/api/node/v1"
	logic "autogo/internal/logic/node"
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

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
