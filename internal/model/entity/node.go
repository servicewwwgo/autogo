// Package entity 定义了节点相关的数据实体结构
// 用于表示浏览器节点的基本信息和标识
package entity

// Node 表示一个浏览器节点实体，包含节点的基本信息和身份标识
// 节点是连接到WebSocket服务器的浏览器实例，每个节点可以有多个标签页
type Node struct {
	// NodeType 表示节点的类型，用于区分不同类型的浏览器节点
	NodeType string `json:"node_type"`
	// NodeID 是节点的唯一标识符，用于在系统中唯一标识一个节点
	NodeID string `json:"node_id"`
	// NodeName 是节点的名称，用于人类可读的节点标识
	NodeName string `json:"node_name"`
	// NodeToken 是节点的认证令牌，用于验证节点的身份和权限
	NodeToken string `json:"node_token"`
}

