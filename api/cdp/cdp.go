// Package cdp 定义了Chrome DevTools Protocol (CDP) 命令执行相关的API接口
//
// 业务逻辑：提供CDP命令执行的API接口定义，接收客户端请求并在远程节点上执行CDP命令，
// 实现浏览器自动化控制的HTTP接口层，支持页面操作、元素查找、脚本执行等CDP功能的API调用。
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
//   - api/cdp/v1/cdp.go - API请求和响应结构定义
//   - internal/controller/cdp/cdp.go - CDP控制器实现
//   - internal/logic/cdp/cdp.go - CDP命令执行逻辑层
package cdp

import (
	v1 "autogo/api/cdp/v1"
	"context"
)

// ICDPV1 是CDP命令接口，定义了CDP命令执行相关的所有API方法
//
// 业务逻辑：定义CDP命令执行API的接口契约，由控制器层实现，用于处理CDP命令执行的HTTP请求，
// 实现API接口与实现的分离，支持依赖注入和接口测试，满足代码分层和可测试性的需求。
//
// 实现方式：使用Go标准接口定义，包含CDP方法，接收请求和响应结构体，返回响应和错误，
// 由控制器层实现接口，通过依赖注入方式注册到路由系统。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 方法签名必须与控制器实现一致
//
// 相关代码：
//   - internal/controller/cdp/cdp.go - CDP控制器实现此接口
//   - api/cdp/v1/cdp.go - 请求和响应结构体定义
type ICDPV1 interface {
	// CDP 在指定节点上执行CDP命令
	//
	// 业务逻辑：接收CDP命令，通过WebSocket发送给节点执行，并等待执行结果返回，
	// 实现浏览器自动化控制的高级功能，支持页面操作、网络拦截、性能监控等CDP功能。
	//
	// 实现方式：调用逻辑层ExecuteCDPCommand函数，通过WebSocket发送命令到节点，
	// 等待30秒收集执行结果，返回命令执行结果。
	//
	// 注意事项：
	//   - CDP命令执行是异步的，API会等待结果返回（最多30秒）
	//   - 支持所有Chrome DevTools Protocol支持的命令类型
	//   - 节点不在线时命令执行会失败，需要确保节点已连接
	//
	// 相关代码：
	//   - internal/logic/cdp/cdp.go - ExecuteCDPCommand函数
	//   - internal/websocket/server.go - SendToNode方法发送命令
	CDP(ctx context.Context, req *v1.CDPReq) (res *v1.CDPRes, err error)
}
