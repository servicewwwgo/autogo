// Package hello 实现了Hello World示例相关的控制器
//
// 业务逻辑：提供Hello World示例接口，用于测试API服务是否正常运行，
// 验证HTTP请求处理和响应返回的基本功能，作为系统健康检查的简单示例。
//
// 实现方式：使用GoFrame框架的分层架构，控制器层接收HTTP请求并返回简单的文本响应，
// 不涉及复杂的业务逻辑，主要用于演示和测试目的。
//
// 注意事项：
//   - 这是一个示例控制器，实际业务中可能不需要此功能
//   - 响应内容固定为"Hello World! v1.0.0"，不包含动态内容
//
// 相关代码：
//   - internal/controller/hello/hello_v1_hello.go - Hello方法实现
package hello
