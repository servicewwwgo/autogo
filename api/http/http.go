// Package http 定义了HTTP请求执行相关的API接口
// 提供HTTP请求执行等功能，用于HTTP API层
package http

import (
	v1 "autogo/api/http/v1"
	"context"
)

// IHTTPV1 是HTTP请求接口，定义了HTTP请求执行相关的所有API方法
// 该接口由控制器层实现，用于处理HTTP请求执行的HTTP请求
type IHTTPV1 interface {
	// HTTP 在指定节点上执行HTTP请求
	// 接收HTTP请求，通过WebSocket发送给节点执行，并等待执行结果返回
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: 执行HTTP请求的请求参数，包含节点ID和HTTP请求信息
	// 返回值: res是HTTP请求执行结果响应，包含请求执行结果；err是错误信息（如果有）
	HTTP(ctx context.Context, req *v1.HTTPReq) (res *v1.HTTPRes, err error)
}
