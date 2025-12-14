// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT. 
// =================================================================================

// Package hello 实现了Hello示例相关的控制器
// 提供Hello示例API的控制器实现，用于测试和演示
package hello

import (
	"node/api/hello"
)

// ControllerV1 是Hello控制器V1版本，实现了Hello示例相关的API接口
// 该控制器负责处理Hello示例的HTTP请求
type ControllerV1 struct{}

// NewV1 创建并返回一个新的Hello控制器V1实例
// 返回实现了IHelloV1接口的控制器实例，用于处理Hello示例的HTTP请求
func NewV1() hello.IHelloV1 {
	return &ControllerV1{}
}

