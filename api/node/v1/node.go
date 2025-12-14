// Package v1 定义了节点管理API的v1版本请求和响应结构
// 包含节点列表查询的请求参数和响应数据结构
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// NodeListReq 是获取节点列表的请求结构
// 该请求不需要任何参数，直接通过GET方法访问即可获取所有节点列表
type NodeListReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/node/list
	// method: HTTP方法为GET
	// tags: API标签为Node，用于API文档分组
	// summary: API摘要为"获取浏览器节点列表"
	g.Meta `path:"/api/node/list" tags:"Node" method:"get" summary:"获取浏览器节点列表"`
}

// NodeListRes 是获取节点列表的响应结构
// 包含所有节点的信息列表
type NodeListRes struct {
	// List 是节点信息列表，包含所有已连接节点的详细信息
	List []NodeInfo `json:"list"`
}

// NodeInfo 是节点信息结构，表示一个浏览器节点的基本信息
// 用于在API响应中返回节点的详细信息
type NodeInfo struct {
	// NodeType 是节点的类型，用于区分不同类型的浏览器节点
	NodeType string `json:"node_type"`
	// NodeID 是节点的唯一标识符，用于在系统中唯一标识一个节点
	NodeID string `json:"node_id"`
	// NodeName 是节点的名称，用于人类可读的节点标识
	NodeName string `json:"node_name"`
	// NodeToken 是节点的认证令牌，用于验证节点的身份和权限
	NodeToken string `json:"node_token"`
}

