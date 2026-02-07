// Package v1 定义了节点管理API的v1版本请求和响应结构
//
// 业务逻辑：提供节点管理的HTTP API接口定义，接收客户端请求并查询节点信息，
// 实现节点列表查询和节点详情查询功能，支持分页查询和按名称查询，满足节点监控和管理需求。
//
// 实现方式：使用GoFrame框架的API定义结构，通过g.Meta标签定义路由元数据，包括API路径、HTTP方法、标签和摘要信息，
// 支持查询参数（分页参数、节点名称等），通过节点管理器获取节点信息，实现节点信息的查询和管理功能。
//
// 注意事项：
//   - 节点信息存储在内存中，服务重启后节点信息会丢失
//   - 节点列表支持分页查询，默认每页10条，最大100条
//   - 节点名称查询支持模糊匹配，可能返回多个匹配的节点
//   - 节点信息包含节点类型、ID、名称和令牌，不包含连接状态
//
// 相关代码：
//   - internal/controller/node/node.go - 节点控制器实现
//   - internal/logic/node/node.go - 节点管理逻辑层
//   - internal/manager/node_manager.go - 节点管理器
//   - internal/websocket/server.go - WebSocket服务器管理节点连接
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// NodeListReq 是获取节点列表的请求结构
//
// 业务逻辑：定义获取节点列表的请求参数，支持分页查询，用于查询当前系统中已连接的浏览器节点信息，
// 实现节点监控和管理功能，支持通过页码和每页大小控制返回的节点数量，满足节点列表展示的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/node/list，方法为GET，标签为Node，
// 页码和每页大小从URL查询参数中获取，支持默认值（page默认为1，pageSize默认为10），通过节点管理器查询节点列表。
//
// 注意事项：
//   - page是可选参数，默认为1，从1开始计数
//   - pageSize是可选参数，默认为10，最小值为1，最大值为100
//   - 节点列表按节点ID排序，分页查询时返回对应页的节点数据
//   - 节点信息包含节点类型、ID、名称和令牌，不包含连接状态和标签页信息
//
// 相关代码：
//   - internal/controller/node/node.go - NodeList方法处理此请求
//   - internal/logic/node/node.go - GetNodeList函数查询节点列表
//   - internal/manager/node_manager.go - GetAllNodes方法获取所有节点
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
//
// 业务逻辑：返回节点列表查询结果，包含分页信息和节点信息列表，用于展示当前系统中已连接的浏览器节点，
// 实现节点监控和管理功能，支持分页展示，满足节点列表展示和分页导航的需求。
//
// 实现方式：使用标准分页响应结构，包含总数、当前页码、每页大小和节点列表，节点列表使用NodeInfo结构体数组，
// 通过节点管理器查询节点信息并构建分页响应，支持空列表和单页数据展示。
//
// 注意事项：
//   - total表示节点总数，用于计算总页数和显示分页信息
//   - page表示当前页码，pageSize表示每页大小，list包含当前页的节点数据
//   - 如果节点列表为空，list为空数组，total为0
//   - 节点信息包含节点类型、ID、名称和令牌，不包含连接状态和标签页信息
//
// 相关代码：
//   - internal/controller/node/node.go - NodeList方法返回此响应
//   - internal/logic/node/node.go - GetNodeList函数构建此响应
//   - NodeInfo结构体 - 节点信息结构定义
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
//
// 业务逻辑：定义节点信息的结构，用于在API响应中返回节点的详细信息，包括节点类型、ID、名称和令牌，
// 实现节点信息的标准化展示，满足节点监控和管理功能的需求，支持节点列表和节点详情查询。
//
// 实现方式：使用标准结构体定义节点信息字段，包含节点类型、ID、名称和令牌，通过JSON标签定义序列化格式，
// 从节点管理器的节点实体中提取信息并构建响应，支持节点列表和节点详情两种场景。
//
// 注意事项：
//   - node_type表示节点类型，用于区分不同类型的浏览器节点
//   - node_id是节点的唯一标识符，用于在系统中唯一标识一个节点
//   - node_name是节点的名称，用于人类可读的节点标识
//   - node_token是节点的认证令牌，用于验证节点的身份和权限
//   - 不包含连接状态、标签页信息等动态信息
//
// 相关代码：
//   - internal/model/entity/node.go - Node结构体定义
//   - internal/manager/node_manager.go - 节点管理器存储节点信息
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
//
// 业务逻辑：定义通过节点名称获取节点详情的请求参数，根据节点名称查询节点信息，用于节点详情查询功能，
// 实现节点信息的精确查询，支持通过节点名称查找节点，满足节点管理和监控场景的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/node/detail-by-name，方法为GET，标签为Node，
// 节点名称从URL查询参数中获取，必填项，通过节点管理器查询匹配的节点信息，支持模糊匹配。
//
// 注意事项：
//   - node_name是必填项，必须存在于URL查询参数中
//   - 节点名称查询支持模糊匹配，可能返回多个匹配的节点
//   - 如果未找到匹配的节点，返回空列表
//   - 节点信息包含节点类型、ID、名称和令牌，不包含连接状态和标签页信息
//
// 相关代码：
//   - internal/controller/node/node.go - NodeDetailByName方法处理此请求
//   - internal/logic/node/node.go - GetNodeDetailByName函数查询节点详情
//   - internal/manager/node_manager.go - GetNodesByName方法按名称查询节点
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
//
// 业务逻辑：返回通过节点名称查询的节点详情结果，包含匹配的所有节点信息列表和总数，用于展示节点详情查询结果，
// 实现节点信息的精确查询功能，支持模糊匹配，满足节点管理和监控场景的需求。
//
// 实现方式：使用标准响应结构，包含节点列表和总数，节点列表使用NodeInfo结构体数组，通过节点管理器查询匹配的节点信息，
// 支持返回多个匹配的节点（模糊匹配），如果未找到匹配的节点则返回空列表。
//
// 注意事项：
//   - list包含所有匹配节点名称的节点信息，可能包含多个节点（模糊匹配）
//   - total表示匹配的节点总数，用于显示查询结果数量
//   - 如果未找到匹配的节点，list为空数组，total为0
//   - 节点信息包含节点类型、ID、名称和令牌，不包含连接状态和标签页信息
//
// 相关代码：
//   - internal/controller/node/node.go - NodeDetailByName方法返回此响应
//   - internal/logic/node/node.go - GetNodeDetailByName函数构建此响应
//   - NodeInfo结构体 - 节点信息结构定义
type NodeDetailByNameRes struct {
	// List 是节点信息列表，包含所有匹配该名称的节点详细信息
	List []NodeInfo `json:"list" dc:"节点列表"`
	// Total 是匹配的节点总数
	Total int `json:"total" dc:"节点总数"`
}
