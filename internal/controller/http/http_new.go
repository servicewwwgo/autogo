package http

import apihttp "autogo/api/http"

// ControllerV1 是HTTP请求控制器V1版本，实现了HTTP请求执行相关的API接口
// 该控制器负责处理HTTP请求执行的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的HTTP请求控制器V1实例
// 返回实现了IHTTPV1接口的控制器实例，用于处理HTTP请求执行的HTTP请求
func NewV1() apihttp.IHTTPV1 {
	return &ControllerV1{}
}
