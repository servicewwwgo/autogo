// Package http 定义了HTTP请求执行相关的API接口
//
// 业务逻辑：提供HTTP请求执行的API接口定义，接收客户端请求并在远程节点上执行HTTP请求，
// 实现代理HTTP请求功能，支持在节点环境中发起HTTP请求并返回响应，满足爬虫和API测试需求。
//
// 实现方式：使用GoFrame框架的接口定义模式，定义API接口契约，由控制器层实现接口，
// 通过依赖注入方式注册到路由系统，实现接口与实现的分离，支持接口测试和依赖注入。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 所有业务逻辑都在逻辑层实现，接口层只定义契约
//
// 相关代码：
//   - api/http/v1/http.go - API请求和响应结构定义
//   - internal/controller/http/http.go - HTTP控制器实现
//   - internal/logic/http/http.go - HTTP请求执行逻辑层
package http

import (
	v1 "autogo/api/http/v1"
	"context"
)

// IHTTPV1 是HTTP请求接口，定义了HTTP请求执行相关的所有API方法
//
// 业务逻辑：定义HTTP请求执行API的接口契约，由控制器层实现，用于处理HTTP请求执行的HTTP请求，
// 实现API接口与实现的分离，支持依赖注入和接口测试，满足代码分层和可测试性的需求。
//
// 实现方式：使用Go标准接口定义，包含HTTP方法，接收请求和响应结构体，返回响应和错误，
// 由控制器层实现接口，通过依赖注入方式注册到路由系统。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 方法签名必须与控制器实现一致
//
// 相关代码：
//   - internal/controller/http/http.go - HTTP控制器实现此接口
//   - api/http/v1/http.go - 请求和响应结构体定义
type IHTTPV1 interface {
	// HTTP 在指定节点上执行HTTP请求
	//
	// 业务逻辑：接收HTTP请求，通过WebSocket发送给节点执行，并等待执行结果返回，
	// 实现代理HTTP请求功能，支持在节点环境中发起HTTP请求并返回响应，满足爬虫和API测试场景的需求。
	//
	// 实现方式：调用逻辑层ExecuteHTTPRequest函数，通过WebSocket发送请求到节点，
	// 等待30秒收集执行结果，返回请求执行结果。
	//
	// 注意事项：
	//   - HTTP请求执行是异步的，API会等待结果返回（最多30秒）
	//   - 支持所有HTTP方法（GET、POST、PUT、DELETE、PATCH等）
	//   - 节点不在线时请求执行会失败，需要确保节点已连接
	//
	// 相关代码：
	//   - internal/logic/http/http.go - ExecuteHTTPRequest函数
	//   - internal/websocket/server.go - SendToNode方法发送请求
	HTTP(ctx context.Context, req *v1.HTTPReq) (res *v1.HTTPRes, err error)
}
