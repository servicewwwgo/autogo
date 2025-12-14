// Package hello 实现了Hello示例相关的控制器方法
// 提供Hello示例API的实现，用于测试和演示
package hello

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"

	"node/api/hello/v1"
)

// Hello 处理Hello示例的HTTP请求
// 返回一个简单的"Hello World!"文本响应，用于API测试和健康检查
// ctx: 请求上下文，包含请求信息和响应写入器
// req: Hello请求参数（该请求不需要参数）
// 返回值: res是Hello响应；err是错误信息（如果有）
func (c *ControllerV1) Hello(ctx context.Context, req *v1.HelloReq) (res *v1.HelloRes, err error) {
	// 从上下文获取请求对象，直接写入响应文本
	g.RequestFromCtx(ctx).Response.Writeln("Hello World!")
	return
}
