package node

import "autogo/api/node"

// ControllerV1 是节点控制器V1版本，实现了节点管理相关的API接口
// 该控制器负责处理节点相关的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的节点控制器V1实例
// 返回实现了INodeV1接口的控制器实例，用于处理节点管理的HTTP请求
func NewV1() node.INodeV1 {
	return &ControllerV1{}
}
