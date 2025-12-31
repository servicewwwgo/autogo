// Package entity 定义了Chrome DevTools Protocol (CDP) 相关的数据实体结构
// 包括CDP命令的结构和CDP命令执行结果的结构
package entity

type HttpMessageData struct {
	Method  string            `json:"method"`
	Url     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
	Timeout int               `json:"timeout,omitempty"`
}

// HttpMessage 表示一个 Http 请求消息实体
// Http 请求消息用于在浏览器节点上执行 Http 请求，获取远程资源
type HttpMessage struct {
	// Type 是 Http 命令的类型，用于标识要执行的 Http 命令类型（如 http_request 等）
	// 该字段为必填项，使用v:"required"进行验证
	Type string `json:"type" v:"required" dc:"请求类型"`
	// ID 是请求的唯一标识符，用于跟踪和匹配请求的执行结果
	// 该字段为必填项，使用v:"required"进行验证
	ID string `json:"id" v:"required" dc:"请求ID"`
	// Data 是请求的具体数据，类型为any，包含请求所需的参数
	Data HttpMessageData `json:"data" dc:"请求数据"`
}

type HttpResultData struct {
	StatusCode int               `json:"status"`
	StatusText string            `json:"statusText"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       any               `json:"body,omitempty"`
	Url        string            `json:"url,omitempty"`
}

// HttpResult 表示HTTP请求执行的结果
// 包含请求类型、请求ID、执行是否成功以及返回的数据
type HttpResult struct {
	// Type 是请求的类型，与 HttpMessage 中的Type对应
	Type string `json:"type"`
	// ID 是请求的ID，与 HttpMessage 中的ID对应，用于匹配请求和结果
	ID string `json:"id"`
	// Success 表示请求是否执行成功，true表示成功，false表示失败
	Success bool `json:"success"`
	// Data 是请求执行后返回的数据，类型为any，包含请求的返回值或错误信息
	Data HttpResultData `json:"data"`
}
