// Package entity 定义了HTTP请求相关的数据实体结构
// 包括HTTP请求消息的结构和HTTP请求执行结果的结构
package entity

// HttpMessageData 表示HTTP请求的具体数据
//
// 业务逻辑：封装HTTP请求的详细信息，用于在浏览器节点上执行HTTP请求，
// 支持通过浏览器环境发起请求，可以绕过CORS限制，获取远程资源数据。
//
// 实现方式：使用结构体定义HTTP方法、URL、请求头、请求体和超时时间，
// Headers和Body字段使用omitempty标签，超时时间单位为秒。
//
// 注意事项：
//   - Method字段必须是大写HTTP方法（GET、POST、PUT、DELETE等）
//   - Url字段必须是完整的URL地址（包含协议、域名、路径）
//   - Timeout字段单位为秒，默认值为180秒，设置为0表示使用默认超时
//   - Headers字段为可选，如果为空则不会发送自定义请求头
//   - Body字段为可选，通常用于POST、PUT等需要请求体的方法
//
// 相关代码：
//   - internal/controller/http/http_v1.go - HTTP() 函数构建HttpMessageData
//   - internal/logic/http/http.go - HTTP() 函数发送HTTP请求
type HttpMessageData struct {
	Method  string            `json:"method"`
	Url     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
	Timeout int               `json:"timeout,omitempty"`
}

// HttpMessage 表示一个HTTP请求消息实体
//
// 业务逻辑：封装HTTP请求消息，用于通过WebSocket向浏览器节点发送HTTP请求命令，
// 实现在浏览器环境中执行HTTP请求，支持代理转发、CORS绕过等场景。
//
// 实现方式：使用结构体定义请求类型、唯一ID和请求数据，通过JSON序列化传输，
// Type和ID字段使用v:"required"标签进行必填验证，Data字段包含HttpMessageData结构。
//
// 注意事项：
//   - Type和ID为必填字段，缺少任一字段会导致验证失败
//   - ID必须全局唯一，用于匹配请求和结果，建议使用UUID或时间戳+随机数
//   - Type字段通常为"http_request"，用于标识消息类型
//   - 请求通过WebSocket异步发送，需要通过ID匹配对应的执行结果
//
// 相关代码：
//   - internal/controller/http/http_v1.go - HTTP() 函数构建HttpMessage
//   - internal/logic/http/http.go - HTTP() 函数发送HTTP请求消息
//   - internal/websocket/server.go - handleHTTPMessage() 函数处理HTTP请求执行结果
type HttpMessage struct {
	// Type 是HTTP请求的类型，用于标识要执行的HTTP请求类型（如 http_request 等）
	// 该字段为必填项，使用v:"required"进行验证
	Type string `json:"type" v:"required" dc:"请求类型"`
	// ID 是请求的唯一标识符，用于跟踪和匹配请求的执行结果
	// 该字段为必填项，使用v:"required"进行验证
	ID string `json:"id" v:"required" dc:"请求ID"`
	// Data 是请求的具体数据，包含HTTP请求的详细信息（方法、URL、请求头、请求体等）
	Data HttpMessageData `json:"data" dc:"请求数据"`
}

// HttpResultData 表示HTTP请求执行结果的详细数据
//
// 业务逻辑：封装HTTP请求的响应信息，包含状态码、状态文本、响应头、响应体和最终URL，
// 用于完整地返回HTTP请求的执行结果，支持代理场景下的URL重定向追踪。
//
// 实现方式：使用结构体定义HTTP响应字段，Headers和Body字段使用omitempty标签，
// StatusCode和StatusText字段必填，其他字段为可选。
//
// 注意事项：
//   - StatusCode为0时表示请求未成功执行或发生错误
//   - StatusText字段包含HTTP状态文本（如"OK"、"Not Found"等）
//   - Headers字段可能为空，需要检查nil值
//   - Body字段类型为any，可能是字符串、JSON对象或其他格式
//   - Url字段可能包含重定向后的最终URL，与请求URL可能不同
//
// 相关代码：
//   - internal/controller/http/http_v1.go - HTTP() 函数使用HttpResultData设置HTTP响应
//   - internal/websocket/server.go - handleHTTPMessage() 函数接收HttpResultData
type HttpResultData struct {
	StatusCode int               `json:"status"`
	StatusText string            `json:"statusText"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       any               `json:"body,omitempty"`
	Url        string            `json:"url,omitempty"`
}

// HttpResult 表示HTTP请求执行的结果
//
// 业务逻辑：封装HTTP请求的执行结果，用于从浏览器节点返回请求执行状态和响应数据，
// 支持异步请求执行模式，通过ID匹配对应的请求消息，实现请求-响应模式的HTTP请求交互。
//
// 实现方式：使用结构体定义结果类型、请求ID、成功标志和响应数据，通过JSON序列化传输，
// Success字段标识执行是否成功，Data字段包含HttpResultData结构，提供完整的HTTP响应信息。
//
// 注意事项：
//   - ID必须与对应的HttpMessage.ID匹配，用于关联请求和结果
//   - Success为false时，Data字段可能包含部分响应信息或错误信息
//   - 结果通过HTTPResultManager管理，支持超时等待机制
//   - 结果是一次性消费的，获取后会被删除，多个等待者只有第一个能获取到结果
//
// 相关代码：
//   - internal/manager/http_result_manager.go - AddResult() 和 WaitResult() 函数管理结果
//   - internal/logic/http/http.go - HTTP() 函数等待并返回HTTP请求执行结果
//   - internal/websocket/server.go - handleHTTPMessage() 函数接收并存储HTTP请求执行结果
type HttpResult struct {
	// Type 是请求的类型，与HttpMessage中的Type对应
	Type string `json:"type"`
	// ID 是请求的ID，与HttpMessage中的ID对应，用于匹配请求和结果
	ID string `json:"id"`
	// Success 表示请求是否执行成功，true表示成功，false表示失败
	Success bool `json:"success"`
	// Data 是请求执行后返回的数据，包含HTTP响应的详细信息（状态码、响应头、响应体等）
	Data HttpResultData `json:"data"`
}
