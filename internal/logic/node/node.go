// Package node 实现了节点管理相关的业务逻辑
// 逻辑层负责处理具体的业务逻辑，调用服务层获取数据，并转换为API响应格式
package node

import (
	"context"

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

// NodeList 获取所有节点的列表
// 从节点管理器获取所有节点信息，转换为API响应格式并返回
// ctx: 请求上下文，用于日志记录和请求取消
// req: 获取节点列表的请求参数（该请求不需要参数）
// 返回值: res是节点列表响应，包含所有节点的信息；err是错误信息（如果有）
func (s *sNode) NodeList(ctx context.Context, req *v1.NodeListReq) (res *v1.NodeListRes, err error) {
	g.Log().Infof(ctx, "开始获取节点列表")
	
	// 从服务层获取节点管理器实例
	nodeManager := service.GetNodeManager()
	// 获取所有节点的列表
	nodes := nodeManager.GetAllNodes()
	g.Log().Infof(ctx, "从节点管理器获取到节点数量: %d", len(nodes))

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

	// 记录日志，记录成功获取的节点数量
	g.Log().Infof(ctx, "获取节点列表成功，节点数量: %d", len(list))

	// 返回节点列表响应
	return &v1.NodeListRes{List: list}, nil
}
