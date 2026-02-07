// Package v1 定义了Hello World示例API的v1版本请求和响应结构
//
// 业务逻辑：提供Hello World示例接口，用于测试API服务是否正常运行，
// 验证HTTP请求处理和响应返回的基本功能，作为系统健康检查的简单示例。
//
// 实现方式：使用GoFrame框架的API定义结构，通过g.Meta标签定义路由元数据，
// 包括API路径、HTTP方法、标签和摘要信息，控制器层实现接口并返回简单文本响应。
//
// 注意事项：
//   - 这是一个示例API，实际业务中可能不需要此功能
//   - 响应内容固定为"Hello World! v1.0.0"，不包含动态内容
//   - API路径为/hello，使用GET方法访问
//
// 相关代码：
//   - internal/controller/hello/hello.go - Hello控制器实现
//   - internal/controller/hello/hello_v1_hello.go - Hello方法具体实现
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// HelloReq 是Hello World示例API的请求结构
//
// 业务逻辑：定义Hello World示例API的请求参数，用于接收客户端请求，
// 验证API服务的基本功能和HTTP请求处理能力。
//
// 实现方式：使用g.Meta标签定义路由元数据，包括API路径、HTTP方法、标签和摘要信息，
// 路径为/hello，方法为GET，标签为Hello，摘要为"You first hello api"。
//
// 注意事项：
//   - 此请求结构不包含任何业务参数，仅用于路由定义
//   - API路径为/hello，使用GET方法访问
//   - 这是一个示例API，主要用于测试和演示
//
// 相关代码：
//   - internal/controller/hello/hello_v1_hello.go - Hello方法处理此请求
type HelloReq struct {
	g.Meta `path:"/hello" tags:"Hello" method:"get" summary:"You first hello api"`
}

// HelloRes 是Hello World示例API的响应结构
//
// 业务逻辑：定义Hello World示例API的响应格式，返回简单的文本响应，
// 用于验证API服务的基本功能和响应返回能力。
//
// 实现方式：使用g.Meta标签定义响应元数据，包括响应内容类型为text/html，
// 示例值为"string"，控制器层返回固定的文本内容。
//
// 注意事项：
//   - 响应内容类型为text/html，返回简单的文本内容
//   - 响应内容固定为"Hello World! v1.0.0"，不包含动态内容
//   - 这是一个示例API，主要用于测试和演示
//
// 相关代码：
//   - internal/controller/hello/hello_v1_hello.go - Hello方法返回此响应
type HelloRes struct {
	g.Meta `mime:"text/html" example:"string"`
}
