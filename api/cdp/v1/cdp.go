// Package v1 定义了CDP命令执行API的v1版本请求和响应结构
//
// 业务逻辑：提供Chrome DevTools Protocol (CDP) 命令执行的HTTP API接口定义，接收客户端请求并在远程节点上执行CDP命令，
// 实现浏览器自动化控制的HTTP接口层，支持页面操作、元素查找、脚本执行等CDP功能的API调用，满足高级浏览器控制需求。
//
// 实现方式：使用GoFrame框架的API定义结构，通过g.Meta标签定义路由元数据，包括API路径、HTTP方法、标签和摘要信息，
// 支持路径参数和请求体参数，通过WebSocket与节点通信实现异步CDP命令执行和结果收集。
//
// 注意事项：
//   - CDP命令执行是异步的，API会等待结果返回（最多30秒）
//   - 支持所有Chrome DevTools Protocol支持的命令类型
//   - 节点不在线时命令执行会失败，需要确保节点已连接
//   - 命令执行结果通过命令ID标识，用于结果查询和匹配
//
// 相关代码：
//   - internal/controller/cdp/cdp.go - CDP控制器实现
//   - internal/logic/cdp/cdp.go - CDP命令执行逻辑层
//   - internal/websocket/server.go - WebSocket服务器处理CDP命令
//   - internal/manager/cdp_result_manager.go - CDP结果管理器
package v1

import (
	"autogo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// CDPReq 是执行CDP命令的请求结构
//
// 业务逻辑：定义执行CDP命令的请求参数，接收节点ID和CDP命令信息，用于在指定节点上执行Chrome DevTools Protocol命令，
// 实现浏览器自动化控制的高级功能，支持页面操作、网络拦截、性能监控等CDP功能，满足复杂自动化场景的需求。
//
// 实现方式：使用g.Meta标签定义路由元数据，路径为/api/cdp/{node_id}，方法为POST，标签为CDP，
// 节点ID从URL路径中获取，CDP命令信息从请求体中获取，使用内联方式嵌入entity.CDPCommand结构体。
//
// 注意事项：
//   - node_id是必填项，必须存在于URL路径中，节点必须在线
//   - CDP命令信息包含type（命令类型）、id（命令ID）和data（命令数据）
//   - 命令ID用于标识命令执行结果，必须唯一
//   - 支持所有Chrome DevTools Protocol支持的命令类型
//   - 命令执行是异步的，API会等待结果返回（最多30秒）
//
// 相关代码：
//   - internal/controller/cdp/cdp.go - CDP方法处理此请求
//   - internal/logic/cdp/cdp.go - ExecuteCDPCommand函数执行命令
//   - internal/model/entity/cdp.go - CDPCommand结构体定义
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
//
// 业务逻辑：返回CDP命令执行结果，包含命令类型、命令ID、执行是否成功和返回的数据，
// 用于告知客户端CDP命令执行的最终结果，支持成功和失败两种状态，满足结果查询和错误处理的需求。
//
// 实现方式：使用g.Meta标签定义响应元数据，响应内容类型为application/json，使用内联方式嵌入entity.CDPResult结构体，
// 直接返回CDP命令执行结果的所有字段，包括命令类型、命令ID、成功标志和返回数据。
//
// 注意事项：
//   - 使用内联方式嵌入CDPResult，所有字段直接暴露在响应中
//   - type字段与请求中的命令类型一致，id字段与请求中的命令ID一致
//   - success为true表示命令执行成功，false表示执行失败
//   - data字段包含命令执行的返回数据，类型取决于命令类型
//
// 相关代码：
//   - internal/controller/cdp/cdp.go - CDP方法返回此响应
//   - internal/logic/cdp/cdp.go - ExecuteCDPCommand函数构建此响应
//   - internal/model/entity/cdp.go - CDPResult结构体定义
type CDPRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为application/json
	g.Meta `mime:"application/json"`
	// CDPResult 是CDP命令执行结果，使用内联方式嵌入
	// 包含命令类型、命令ID、执行是否成功和返回数据
	entity.CDPResult `json:",inline"`
}
