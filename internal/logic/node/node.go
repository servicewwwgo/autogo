// Package node 实现了节点管理相关的业务逻辑
// 逻辑层负责处理具体的业务逻辑，调用服务层获取数据，并转换为API响应格式
package node

import (
	"context"
	"fmt"

	v1 "node/api/node/v1"
	"node/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sNode 是节点逻辑实现结构体
// 包含节点管理相关的所有业务逻辑方法
type sNode struct{}

// New 创建并返回一个新的节点逻辑实例
// 返回节点逻辑实现对象，用于处理节点管理相关的业务逻辑
func New() *sNode {
	return &sNode{}
}

// NodeList 获取节点的列表（支持分页）
// 从节点管理器获取所有节点信息，根据分页参数返回指定页的节点数据
// ctx: 请求上下文，用于日志记录和请求取消
// req: 获取节点列表的请求参数，包含分页信息（page和pageSize）
// 返回值: res是节点列表响应，包含分页信息和当前页的节点数据；err是错误信息（如果有）
func (s *sNode) NodeList(ctx context.Context, req *v1.NodeListReq) (res *v1.NodeListRes, err error) {

	page := req.Page
	pageSize := req.PageSize

	g.Log().Infof(ctx, "开始获取节点列表: page=%d, page_size=%d", page, pageSize)

	// 从服务层获取节点管理器实例
	nodeManager := service.GetNodeManager()

	// 获取所有节点的列表
	allNodes, total := nodeManager.GetAllNodeByPage(page, pageSize)

	// 将节点实体转换为API响应格式的节点信息列表
	list := make([]v1.NodeInfo, 0, len(allNodes))

	for _, node := range allNodes {
		list = append(list, v1.NodeInfo{
			NodeType:  node.NodeType,
			NodeID:    node.NodeID,
			NodeName:  node.NodeName,
			NodeToken: node.NodeToken,
		})
	}

	// 记录日志，记录成功获取的节点数量
	g.Log().Infof(ctx, "获取节点列表成功: total=%d, page=%d, page_size=%d, returned=%d", len(allNodes), page, pageSize, len(list))

	// 返回节点列表响应（包含分页信息）
	return &v1.NodeListRes{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		List:     list,
	}, nil
}

// NodeDetailByName 通过节点名称获取节点详情
// 从节点管理器根据节点名称获取所有匹配的节点信息，并转换为API响应格式
// ctx: 请求上下文，用于日志记录和请求取消
// req: 获取节点详情的请求参数，包含节点名称
// 返回值: res是节点详情响应，包含所有匹配的节点信息列表；err是错误信息（如果有）
func (s *sNode) NodeDetailByName(ctx context.Context, req *v1.NodeDetailByNameReq) (res *v1.NodeDetailByNameRes, err error) {
	nodeName := req.NodeName

	g.Log().Infof(ctx, "开始通过节点名称获取节点详情: node_name=%s", nodeName)

	// 从服务层获取节点管理器实例
	nodeManager := service.GetNodeManager()

	// 根据节点名称获取所有匹配的节点信息
	nodes := nodeManager.GetNodesByName(nodeName)
	if len(nodes) == 0 {
		g.Log().Warningf(ctx, "节点不存在: node_name=%s", nodeName)
		return nil, fmt.Errorf("节点不存在: node_name=%s", nodeName)
	}

	// 将节点实体转换为API响应格式的节点信息列表
	list := make([]v1.NodeInfo, 0, len(nodes))
	for _, node := range nodes {
		list = append(list, v1.NodeInfo{
			NodeType:  node.NodeType,
			NodeID:    node.NodeID,
			NodeName:  node.NodeName,
			NodeToken: node.NodeToken,
		})
	}

	g.Log().Infof(ctx, "通过节点名称获取节点详情成功: node_name=%s, count=%d", nodeName, len(list))

	// 返回节点详情响应
	return &v1.NodeDetailByNameRes{
		List:  list,
		Total: len(list),
	}, nil
}
