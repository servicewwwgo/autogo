// Package entity 定义了节点相关的数据实体结构
// 用于表示浏览器节点的基本信息和标识
package entity

// Node 表示一个浏览器节点实体，包含节点的基本信息和身份标识
//
// 业务逻辑：封装浏览器节点的身份信息和元数据，用于标识和管理连接到系统的浏览器实例，
// 支持多节点分布式部署，每个节点可以管理多个标签页，实现浏览器资源的统一调度和管理。
//
// 实现方式：使用结构体定义节点类型、唯一ID、名称和认证令牌，通过JSON序列化传输，
// 节点信息存储在NodeManager中，通过TTL机制自动管理节点生命周期，支持节点名称到ID的映射查询。
//
// 注意事项：
//   - NodeID必须全局唯一，用于在系统中唯一标识一个节点
//   - NodeName用于人类可读的节点标识，支持通过名称查询节点，但多个节点使用相同名称时只有最后一个会被映射
//   - NodeToken用于节点身份验证，必须与服务器配置的令牌匹配才能成功连接
//   - NodeType用于区分不同类型的浏览器节点（如Chrome、Firefox等），可用于节点筛选和统计
//   - 节点通过WebSocket连接注册，断开连接后节点信息会被自动清理（TTL过期）
//   - 节点发送心跳时会更新TTL，默认TTL为30分钟
//
// 相关代码：
//   - internal/manager/node_manager.go - NodeManager管理节点的注册、查询和删除
//   - internal/websocket/server.go - handleLoginMessage() 函数注册节点
//   - internal/logic/node/node.go - 节点相关的业务逻辑（查询节点列表、节点信息等）
type Node struct {
	// NodeType 表示节点的类型，用于区分不同类型的浏览器节点（如Chrome、Firefox等）
	NodeType string `json:"node_type"`
	// NodeID 是节点的唯一标识符，用于在系统中唯一标识一个节点
	NodeID string `json:"node_id"`
	// NodeName 是节点的名称，用于人类可读的节点标识，支持通过名称查询节点
	NodeName string `json:"node_name"`
	// NodeToken 是节点的认证令牌，用于验证节点的身份和权限，必须与服务器配置匹配
	NodeToken string `json:"node_token"`
}
