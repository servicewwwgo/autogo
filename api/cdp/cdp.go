// Package cdp 定义了Chrome DevTools Protocol (CDP) 命令执行相关的API接口
// 提供CDP命令执行等功能，用于HTTP API层
package cdp

import (
	v1 "autogo/api/cdp/v1"
	"context"
)

// ICDPV1 是CDP命令接口，定义了CDP命令执行相关的所有API方法
// 该接口由控制器层实现，用于处理CDP命令执行的HTTP请求
type ICDPV1 interface {
	// CDP 在指定节点上执行CDP命令
	// 接收CDP命令，通过WebSocket发送给节点执行，并等待执行结果返回
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: 执行CDP命令的请求参数，包含节点ID和CDP命令信息
	// 返回值: res是CDP命令执行结果响应，包含命令执行结果；err是错误信息（如果有）
	CDP(ctx context.Context, req *v1.CDPReq) (res *v1.CDPRes, err error)
}
