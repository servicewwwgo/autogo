// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

// Package hello 定义了Hello示例相关的API接口
// 这是一个示例API，用于演示GoFrame框架的基本用法
package hello

import (
	"context"

	"node/api/hello/v1"
)

// IHelloV1 是Hello示例接口，定义了Hello相关的API方法
// 该接口由控制器层实现，用于处理Hello示例的HTTP请求
type IHelloV1 interface {
	// Hello 是Hello示例方法，用于测试API是否正常工作
	// 返回一个简单的Hello响应，通常用于健康检查或API测试
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: Hello请求参数
	// 返回值: res是Hello响应；err是错误信息（如果有）
	Hello(ctx context.Context, req *v1.HelloReq) (res *v1.HelloRes, err error)
}
