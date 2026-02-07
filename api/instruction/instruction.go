// Package instruction 定义了指令执行相关的API接口
//
// 业务逻辑：提供指令执行的API接口定义，接收客户端请求并在远程节点的指定标签页上执行指令列表，
// 实现浏览器自动化控制功能，支持页面操作、元素查找、脚本执行等指令功能，满足自动化测试和爬虫需求。
//
// 实现方式：使用GoFrame框架的接口定义模式，定义API接口契约，由控制器层实现接口，
// 通过依赖注入方式注册到路由系统，实现接口与实现的分离，支持接口测试和依赖注入。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 所有业务逻辑都在逻辑层实现，接口层只定义契约
//
// 相关代码：
//   - api/instruction/v1/instruction.go - API请求和响应结构定义
//   - internal/controller/instruction/instruction.go - 指令控制器实现
//   - internal/logic/instruction/instruction.go - 指令执行逻辑层
package instruction

import (
	v1 "autogo/api/instruction/v1"
	"context"
)

// IInstructionV1 是指令管理接口，定义了指令执行相关的所有API方法
//
// 业务逻辑：定义指令执行API的接口契约，由控制器层实现，用于处理指令执行的HTTP请求，
// 实现API接口与实现的分离，支持依赖注入和接口测试，满足代码分层和可测试性的需求。
//
// 实现方式：使用Go标准接口定义，包含Instruction和GetResult两个方法，接收请求和响应结构体，
// 返回响应和错误，由控制器层实现接口，通过依赖注入方式注册到路由系统。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 方法签名必须与控制器实现一致
//
// 相关代码：
//   - internal/controller/instruction/instruction.go - 指令控制器实现此接口
//   - api/instruction/v1/instruction.go - 请求和响应结构体定义
type IInstructionV1 interface {
	// Instruction 在指定节点的指定标签页上执行指令列表
	//
	// 业务逻辑：接收指令列表，通过WebSocket发送给节点执行，并等待执行结果返回，
	// 实现浏览器自动化控制功能，支持页面操作、元素查找、脚本执行等指令功能。
	//
	// 实现方式：调用逻辑层ExecuteInstructions函数，通过WebSocket发送指令到节点，
	// 等待30秒收集执行结果，返回已收到的结果和未完成的指令ID列表。
	//
	// 注意事项：
	//   - 指令执行是异步的，API立即返回，结果通过轮询方式获取
	//   - 如果30秒内未收到所有指令的结果，未完成的指令ID会在响应中返回
	//   - 节点不在线时指令下发会失败，需要确保节点已连接
	//
	// 相关代码：
	//   - internal/logic/instruction/instruction.go - ExecuteInstructions函数
	//   - internal/websocket/server.go - SendToNode方法发送指令
	Instruction(ctx context.Context, req *v1.InstructionReq) (res *v1.InstructionRes, err error)

	// GetResult 获取指令执行结果
	//
	// 业务逻辑：根据指令ID查询指令的执行结果，用于异步获取指令执行结果，
	// 支持长时间执行的指令结果查询，满足异步执行场景的需求。
	//
	// 实现方式：调用逻辑层GetInstructionResult函数，通过指令结果管理器查询结果，
	// 如果结果不存在则返回错误，如果存在则返回执行结果。
	//
	// 注意事项：
	//   - 如果指令结果不存在，API会返回错误，表示结果尚未返回或已过期
	//   - 结果管理器可能有容量限制，超出限制时旧结果可能被丢弃
	//   - 建议在指令下发后定期轮询此API获取结果
	//
	// 相关代码：
	//   - internal/logic/instruction/instruction.go - GetInstructionResult函数
	//   - internal/manager/instruction_result_manager.go - GetResult方法
	GetResult(ctx context.Context, req *v1.GetResultReq) (res *v1.GetResultRes, err error)
}
