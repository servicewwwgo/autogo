package instruction

import "autogo/api/instruction"

// ControllerV1 是指令控制器V1版本，实现了指令执行相关的API接口
// 该控制器负责处理指令执行的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的指令控制器V1实例
// 返回实现了IInstructionV1接口的控制器实例，用于处理指令执行的HTTP请求
func NewV1() instruction.IInstructionV1 {
	return &ControllerV1{}
}
