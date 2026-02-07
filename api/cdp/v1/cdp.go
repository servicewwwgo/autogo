// Package v1 定义了CDP命令执行API的v1版本请求和响应结构
// 包含CDP命令执行的请求参数和响应数据结构
package v1

import (
	"autogo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// CDPReq 是执行CDP命令的请求结构
// 需要提供节点ID和CDP命令信息（命令类型、命令ID、命令数据）
type CDPReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/api/cdp/{node_id}，其中{node_id}是路径参数
	// method: HTTP方法为POST
	// tags: API标签为CDP，用于API文档分组
	// summary: API摘要为"运行CDP命令"
	g.Meta `path:"/api/cdp/{node_id}" tags:"CDP" method:"post" summary:"运行CDP命令"`
	// NodeID 是节点ID，从URL路径中获取，必填项
	// in:"path" 表示该参数来自URL路径
	// v:"required" 表示该参数为必填项
	// dc:"节点ID" 是参数描述，用于API文档
	NodeID string `json:"node_id" in:"path" v:"required" dc:"节点ID"`
	// CDPCommand 是CDP命令信息，使用内联方式嵌入
	// 包含命令类型（Type）、命令ID（ID）和命令数据（Data）
	entity.CDPCommand `json:",inline"`
}

// CDPRes 是执行CDP命令的响应结构
// 使用内联方式嵌入CDPResult结构，直接返回CDP命令执行结果
type CDPRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// CDPResult 是CDP命令执行结果，使用内联方式嵌入
	// 包含命令类型、命令ID、执行是否成功和返回数据
	entity.CDPResult `json:",inline"`
}
