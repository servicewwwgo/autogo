// Package v1 定义了HTTP请求执行API的v1版本请求和响应结构
// 包含HTTP请求执行的请求参数和响应数据结构
package v1

import (
	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// HTTPReq 是执行HTTP请求的请求结构
// 需要提供节点ID和HTTP请求信息（请求ID、URL、方法、请求头、请求体）
type HTTPReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/http/{node_id}，其中{node_id}是路径参数
	// method: HTTP方法为POST
	// tags: API标签为HTTP，用于API文档分组
	// summary: API摘要为"执行HTTP请求"
	g.Meta `path:"/api/http/{node_id}" tags:"HTTP" method:"post" summary:"执行HTTP请求"`
	// NodeID 是节点ID，从URL路径中获取，必填项
	// in:"path" 表示该参数来自URL路径
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"path" v:"required" dc:"节点ID"`
	// HTTPCommand 是HTTP请求信息，使用内联方式嵌入
	// 包含请求ID（ID）、URL、方法（Method）、请求头（Headers）和请求体（Body）
	entity.HTTPCommand `json:",inline"`
}

// HTTPRes 是执行HTTP请求的响应结构
// 使用内联方式嵌入HTTPResult结构，直接返回HTTP请求执行结果
type HTTPRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// HTTPResult 是HTTP请求执行结果，使用内联方式嵌入
	// 包含请求ID、执行是否成功、状态码、响应头、响应体和错误信息
	entity.HTTPResult `json:",inline"`
}
