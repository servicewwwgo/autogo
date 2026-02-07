// Package v1 定义了HTTP请求执行API的v1版本请求和响应结构
//
// 业务逻辑：提供HTTP请求执行的HTTP API接口定义，接收客户端请求并在远程节点上执行HTTP请求，
// 实现代理HTTP请求功能，支持在节点环境中发起HTTP请求并返回响应，满足爬虫和API测试需求。
//
// 实现方式：使用GoFrame框架的API定义结构，通过g.Meta标签定义路由元数据，包括API路径、HTTP方法、标签和摘要信息，
// 支持路径参数和请求体参数，通过WebSocket与节点通信实现异步HTTP请求执行和结果收集。
//
// 注意事项：
//   - HTTP请求执行是异步的，API会等待结果返回（最多30秒）
//   - 支持所有HTTP方法和请求类型（GET、POST、PUT、DELETE等）
//   - 节点不在线时请求执行会失败，需要确保节点已连接
//   - 请求执行结果通过请求ID标识，用于结果查询和匹配
//
// 相关代码：
//   - internal/controller/http/http.go - HTTP控制器实现
//   - internal/logic/http/http.go - HTTP请求执行逻辑层
//   - internal/websocket/server.go - WebSocket服务器处理HTTP请求
//   - internal/manager/http_result_manager.go - HTTP结果管理器
package v1

import (
	"autogo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// HTTPReq 是执行HTTP请求的请求结构
//
// 业务逻辑：定义执行HTTP请求的请求参数，接收节点ID和HTTP请求信息，用于在指定节点上执行HTTP请求，
// 实现代理HTTP请求功能，支持在节点环境中发起HTTP请求并返回响应，满足爬虫和API测试场景的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/http/{node_id}，方法为POST，标签为HTTP，
// 节点ID从URL路径中获取，HTTP请求信息从请求体中获取，使用内联方式嵌入entity.HttpMessage结构体。
//
// 注意事项：
//   - node_id是必填项，必须存在于URL路径中，节点必须在线
//   - HTTP请求信息包含type（请求类型）、id（请求ID）和data（请求数据）
//   - 请求ID用于标识请求执行结果，必须唯一
//   - 支持所有HTTP方法（GET、POST、PUT、DELETE、PATCH等）
//   - 请求执行是异步的，API会等待结果返回（最多30秒）
//
// 相关代码：
//   - internal/controller/http/http.go - HTTP方法处理此请求
//   - internal/logic/http/http.go - ExecuteHTTPRequest函数执行请求
//   - internal/model/entity/http.go - HttpMessage结构体定义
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
	// HttpMessage 是HTTP请求信息，使用内联方式嵌入
	// 包含请求类型（Type）、请求ID（ID）和请求数据（Data）
	entity.HttpMessage `json:",inline"`
}

// HTTPRes 是执行HTTP请求的响应结构
//
// 业务逻辑：返回HTTP请求执行结果，包含请求类型、请求ID、执行是否成功和返回的数据，
// 用于告知客户端HTTP请求执行的最终结果，支持成功和失败两种状态，满足结果查询和错误处理的需求。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，使用内联方式嵌入entity.HttpResult结构体，
// 直接返回HTTP请求执行结果的所有字段，包括请求类型、请求ID、成功标志和返回数据。
//
// 注意事项：
//   - 使用内联方式嵌入HttpResult，所有字段直接暴露在响应中
//   - type字段与请求中的请求类型一致，id字段与请求中的请求ID一致
//   - success为true表示请求执行成功，false表示执行失败
//   - data字段包含请求执行的返回数据，通常包含HTTP响应状态码、响应头和响应体
//
// 相关代码：
//   - internal/controller/http/http.go - HTTP方法返回此响应
//   - internal/logic/http/http.go - ExecuteHTTPRequest函数构建此响应
//   - internal/model/entity/http.go - HttpResult结构体定义
type HTTPRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// HttpResult 是HTTP请求执行结果，使用内联方式嵌入
	// 包含请求类型、请求ID、执行是否成功和返回数据
	entity.HttpResult `json:",inline"`
}
