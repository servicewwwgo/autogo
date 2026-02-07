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

import "autogo/api/instruction"

// ControllerV1 是指令控制器V1版本，实现了指令执行相关的API接口
//
// 业务逻辑：封装指令执行的控制器方法，提供V1版本的API接口实现，
// 作为HTTP请求与业务逻辑之间的桥梁，负责请求参数解析和响应格式化。
//
// 实现方式：使用空结构体实现，所有方法都是值接收者，无需维护状态，
// 通过实现instruction.IInstructionV1接口定义的方法来处理HTTP请求。
//
// 注意事项：
//   - 结构体不包含任何字段，所有方法都是无状态的
//   - 通过NewV1()函数创建实例，符合GoFrame框架的规范
//   - 所有业务逻辑都委托给逻辑层处理
//
// 相关代码：
//   - internal/controller/instruction/instruction_v1.go - 控制器方法实现
//   - internal/logic/instruction/instruction.go - 逻辑层实现
type ControllerV1 struct{}

// NewV1 创建并返回一个新的指令控制器V1实例
//
// 业务逻辑：创建指令控制器实例，供路由层调用，实现依赖注入和实例管理，
// 确保控制器实例的正确初始化和接口实现。
//
// 实现方式：返回ControllerV1结构体的新实例，实现instruction.IInstructionV1接口
//
// 注意事项：
//   - 每次调用都返回新实例，但实例是无状态的，可以安全共享
//   - 返回类型是接口类型，便于测试和依赖注入
//
// 相关代码：
//   - api/instruction/instruction.go - IInstructionV1接口定义
//   - internal/controller/instruction/instruction_v1.go - 控制器方法实现
func NewV1() instruction.IInstructionV1 {
	return &ControllerV1{}
}
