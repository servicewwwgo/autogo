// Package v1 定义了标签页管理API的v1版本请求和响应结构
// 包含标签页列表查询的请求参数和响应数据结构
package v1

import (
	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// TabListReq 是获取标签页列表的请求结构
// 需要提供节点ID作为路径参数，用于查询指定节点的标签页列表
type TabListReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/tab/list/{node_id}，其中{node_id}是路径参数
	// method: HTTP方法为GET
	// tags: API标签为Tab，用于API文档分组
	// summary: API摘要为"获取浏览器标签页列表"
	g.Meta `path:"/api/tab/list/{node_id}" tags:"Tab" method:"get" summary:"获取浏览器标签页列表"`
	// NodeID 是节点ID，从URL路径中获取，必填项
	// in:"path" 表示该参数来自URL路径
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"path" v:"required" dc:"节点ID"`
}

// TabListRes 是获取标签页列表的响应结构
// 包含指定节点的所有标签页信息列表
type TabListRes struct {
	// List 是标签页列表，包含指定节点下所有标签页的详细信息（标签页ID、索引、URL等）
	List []entity.Tab `json:"list"`
}
