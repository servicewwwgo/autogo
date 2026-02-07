// Package cdp 实现了Chrome DevTools Protocol (CDP) 命令执行相关的控制器
// 控制器层负责接收HTTP请求，调用逻辑层处理业务，并返回响应
package cdp

import (
	"autogo/api/cdp"
)

// ControllerV1 是CDP命令控制器V1版本，实现了CDP命令执行相关的API接口
// 该控制器负责处理CDP命令执行的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的CDP命令控制器V1实例
// 返回实现了ICDPV1接口的控制器实例，用于处理CDP命令执行的HTTP请求
func NewV1() cdp.ICDPV1 {
	return &ControllerV1{}
}
