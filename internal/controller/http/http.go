// Package http 实现了HTTP请求执行相关的控制器
//
// 业务逻辑：提供HTTP请求执行的HTTP API接口，接收客户端请求并在远程节点上执行HTTP请求，
// 实现代理HTTP请求功能，支持在节点环境中发起HTTP请求并返回响应，满足爬虫和API测试需求。
//
// 实现方式：使用GoFrame框架的分层架构，控制器层接收HTTP请求，调用逻辑层处理业务逻辑，
// 通过WebSocket与节点通信，实现HTTP请求与WebSocket响应的异步通信模式。
//
// 注意事项：
//   - 控制器层只负责请求接收和响应返回，不包含业务逻辑
//   - 所有业务逻辑都在逻辑层实现，保持代码分层清晰
//   - 错误处理由逻辑层返回，控制器层直接透传
//
// 相关代码：
//   - internal/logic/http/http.go - 逻辑层实现HTTP请求执行
//   - internal/websocket/server.go - WebSocket服务器处理HTTP请求
//   - internal/manager/http_result_manager.go - HTTP结果管理器
package http
