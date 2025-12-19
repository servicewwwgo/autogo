// Package v1 定义了节点管理API的v1版本请求和响应结构
// 包含节点列表查询的请求参数和响应数据结构
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// NodeListReq 是获取节点列表的请求结构
// 支持分页查询，可以通过page和pageSize参数控制返回的节点数量
type NodeListReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/node/list
	// method: HTTP方法为GET
	// tags: API标签为Node，用于API文档分组
	// summary: API摘要为"获取浏览器节点列表"
	g.Meta `path:"/api/node/list" tags:"Node" method:"get" summary:"获取浏览器节点列表"`
	// Page 是页码，从1开始，默认为1
	// in:"query" 表示该参数来自URL查询参数
	// d:"1" 表示默认值为1
	// dc:"页码" 是参数描述，用于API文档
	Page int `json:"page" in:"query" d:"1" dc:"页码"`
	// PageSize 是每页大小，默认为10，最大为100
	// in:"query" 表示该参数来自URL查询参数
	// d:"10" 表示默认值为10
	// v:"min:1|max:100" 表示最小值为1，最大值为100
	// dc:"每页大小" 是参数描述，用于API文档
	PageSize int `json:"page_size" in:"query" d:"10" v:"min:1|max:100" dc:"每页大小"`
}

// NodeListRes 是获取节点列表的响应结构
// 包含分页信息和节点信息列表
type NodeListRes struct {
	// Total 是节点总数
	Total int `json:"total" dc:"节点总数"`
	// Page 是当前页码
	Page int `json:"page" dc:"当前页码"`
	// PageSize 是每页大小
	PageSize int `json:"page_size" dc:"每页大小"`
	// List 是节点信息列表，包含当前页的节点详细信息
	List []NodeInfo `json:"list" dc:"节点列表"`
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

// NodeDetailByNameReq 是通过节点名称获取节点详情的请求结构
type NodeDetailByNameReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/node/detail-by-name
	// method: HTTP方法为GET
	// tags: API标签为Node，用于API文档分组
	// summary: API摘要为"通过节点名称获取节点详情"
	g.Meta `path:"/api/node/detail-by-name" tags:"Node" method:"get" summary:"通过节点名称获取节点详情"`
	// NodeName 是节点名称，用于查询节点详情
	// in:"query" 表示该参数来自URL查询参数
	// v:"required" 表示该参数为必填项
	// dc:"节点名称" 是参数描述，用于API文档
	NodeName string `json:"node_name" in:"query" v:"required" dc:"节点名称"`
}

// NodeDetailByNameRes 是通过节点名称获取节点详情的响应结构
// 包含匹配的所有节点信息列表
type NodeDetailByNameRes struct {
	// List 是节点信息列表，包含所有匹配该名称的节点详细信息
	List []NodeInfo `json:"list" dc:"节点列表"`
	// Total 是匹配的节点总数
	Total int `json:"total" dc:"节点总数"`
}