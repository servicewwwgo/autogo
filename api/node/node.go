// Package node 定义了节点管理相关的API接口
// 提供节点列表查询等功能，用于HTTP API层
package node

import (
	v1 "autogo/api/node/v1"
	"context"
)

// INodeV1 是节点管理接口，定义了节点相关的所有API方法
// 该接口由控制器层实现，用于处理节点管理的HTTP请求
type INodeV1 interface {
	// NodeList 获取浏览器节点的列表（支持分页）
	// 返回当前系统中已连接的节点信息，包括节点类型、ID、名称和令牌
	// 支持通过page和pageSize参数进行分页查询
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: 获取节点列表的请求参数，包含分页信息
	// 返回值: res是节点列表响应，包含分页信息和当前页的节点数据；err是错误信息（如果有）
	NodeList(ctx context.Context, req *v1.NodeListReq) (res *v1.NodeListRes, err error)
	// NodeDetailByName 通过节点名称获取节点详情
	// 根据节点名称查询节点信息，返回节点的详细信息
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: 获取节点详情的请求参数，包含节点名称
	// 返回值: res是节点详情响应，包含节点的详细信息；err是错误信息（如果有）
	NodeDetailByName(ctx context.Context, req *v1.NodeDetailByNameReq) (res *v1.NodeDetailByNameRes, err error)
}
