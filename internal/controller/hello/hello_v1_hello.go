package hello

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "autogo/api/hello/v1"
)

// Hello 处理Hello World示例的HTTP请求
//
// 业务逻辑：接收客户端发起的Hello World请求，返回固定的问候文本，
// 用于测试API服务是否正常运行，验证HTTP请求处理和响应返回的基本功能。
//
// 实现方式：直接从请求上下文中获取响应对象，写入固定的文本内容"Hello World! v1.0.0"，
// 不调用逻辑层，直接返回响应，保持实现的简单性。
//
// 注意事项：
//   - 响应内容固定，不包含任何动态信息
//   - 不进行任何业务逻辑处理，仅用于演示和测试
//   - 请求参数req和返回值res在此实现中未使用，但保留以符合接口定义
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和响应对象
//   - req: Hello请求参数（此实现中未使用）
//
// 返回值：
//   - res: Hello响应结果（此实现中返回nil）
//   - err: 错误信息（此实现中返回nil）
//
// 相关代码：
//   - api/hello/v1/hello.go - HelloReq和HelloRes结构体定义
func (c *ControllerV1) Hello(ctx context.Context, req *v1.HelloReq) (res *v1.HelloRes, err error) {
	g.RequestFromCtx(ctx).Response.Writeln("Hello World! v1.0.0")
	return
}
