// Package instruction 实现了指令执行相关的控制器
//
// 业务逻辑：提供指令执行的HTTP API接口，接收客户端请求并在远程节点的指定标签页上执行指令列表，
// 实现浏览器自动化控制功能，支持页面操作、元素查找、脚本执行等指令功能，满足自动化测试和爬虫需求。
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
//   - internal/logic/instruction/instruction.go - 逻辑层实现指令执行
//   - internal/websocket/server.go - WebSocket服务器处理指令
//   - internal/manager/instruction_result_manager.go - 指令结果管理器
package instruction
