package http

import (
	v1 "autogo/api/http/v1"
	logichttp "autogo/internal/logic/http"
	"autogo/internal/model/entity"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
)

// HTTP 处理执行HTTP请求的HTTP请求
//
// 业务逻辑：接收客户端发起的HTTP请求执行请求，在指定的远程节点上执行HTTP请求，
// 实现代理HTTP请求功能，支持在节点环境中发起HTTP请求并返回响应，满足爬虫和API测试需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的HTTP方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点必须在线才能执行HTTP请求，否则逻辑层会返回错误
//   - HTTP请求执行是异步的，通过WebSocket与节点通信
//   - 执行结果通过结果管理器异步返回，默认超时时间为5分钟
//   - 请求参数中的NodeID、Type、ID字段必须有效
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 执行HTTP请求的请求参数，包含节点ID和HTTP请求信息（Method、Url、Headers、Body等）
//
// 返回值：
//   - res: HTTP请求执行结果响应，包含请求执行结果和状态信息
//   - err: 错误信息，如果节点不存在、节点离线或执行失败时返回
//
// 相关代码：
//   - internal/logic/http/http.go - HTTP() 方法实现业务逻辑
//   - internal/websocket/server.go - WebSocket服务器处理HTTP请求
//   - internal/manager/http_result_manager.go - HTTP结果管理器
func (c *ControllerV1) HTTP(ctx context.Context, req *v1.HTTPReq) (res *v1.HTTPRes, err error) {
	g.Log().Infof(ctx, "收到执行HTTP请求请求: node_id=%s, type=%s, id=%s", req.NodeID, req.Type, req.ID)
	return logichttp.New().HTTP(ctx, req)
}

// HTTPProxy 处理HTTP代理请求
//
// 业务逻辑：接收用户的HTTP请求，将其转换为内部HttpMessage格式并通过WebSocket发送给节点执行，
// 实现HTTP代理功能，允许用户通过API网关在远程节点上执行HTTP请求，满足代理转发和爬虫需求。
//
// 实现方式：从HTTP请求中提取方法、路径、请求头、请求体等信息，构建HttpMessage结构体，
// 调用逻辑层的HTTP方法执行请求，然后将执行结果（状态码、响应头、响应体）设置到HTTP响应中返回给用户。
//
// 注意事项：
//   - 节点ID必须通过路径参数或查询参数提供，格式为 /api/http/{node_id}/...
//   - 如果节点ID为空，返回400错误
//   - 代理主机地址从配置文件读取，也可以通过Proxy-Host请求头覆盖
//   - 如果代理主机未配置，返回503错误
//   - Authorization请求头会被自动删除，避免泄露认证信息
//   - 请求体通过io.ReadAll读取，大文件可能导致内存问题
//   - 默认请求超时时间为180秒
//   - 响应状态码、响应头、响应体都从执行结果中获取
//
// 参数说明：
//   - r: GoFrame HTTP请求对象，包含请求的所有信息（方法、路径、请求头、请求体等）
//
// 相关代码：
//   - internal/logic/http/http.go - HTTP() 方法执行HTTP请求
//   - internal/model/entity/http.go - HttpMessage结构体定义
//   - internal/websocket/server.go - WebSocket服务器处理HTTP请求
func (c *ControllerV1) HTTPProxy(r *ghttp.Request) {
	ctx := r.GetCtx()
	nodeID := r.Get("node_id").String()

	if nodeID == "" {
		r.Response.Status = http.StatusBadRequest
		r.Response.WriteJson(g.Map{
			"error": "节点ID不能为空",
		})
		return
	}

	proxyHost := g.Cfg().MustGet(ctx, "http.proxy_host").String()

	if proxyHost == "" {
		r.Response.Status = http.StatusServiceUnavailable
		r.Response.WriteJson(g.Map{
			"error": "代理主机未配置，无法进行HTTP代理",
		})
		return
	}

	// 获取请求方法
	method := r.Method

	// 获取请求路径，删除 /api/http/{node_id} 前缀
	// 包含查询字符串的完整URL
	requestPath := r.URL.Path
	prefix := "/api/http/" + nodeID
	if strings.HasPrefix(requestPath, prefix) {
		requestPath = strings.TrimPrefix(requestPath, prefix)
		if requestPath == "" {
			requestPath = "/"
		}
	}
	// 添加查询字符串（如果有）
	if r.URL.RawQuery != "" {
		requestPath = requestPath + "?" + r.URL.RawQuery
	}

	// 获取请求头，删除 Authorization 字段
	headers := make(map[string]string)
	for key, values := range r.Header {
		if strings.ToLower(key) == "authorization" {
			continue // 跳过 Authorization 头
		}
		if strings.ToLower(key) == "proxy-host" {
			proxyHost = values[0] // 使用代理主机头中的值替换默认代理主机
			continue
		}
		if len(values) > 0 {
			headers[key] = values[0] // 只取第一个值
		}
	}

	// 获取请求体
	var body string
	if r.Body != nil {
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			g.Log().Errorf(ctx, "读取请求体失败: %v", err)
			r.Response.Status = http.StatusInternalServerError
			r.Response.WriteJson(g.Map{
				"error": "读取请求体失败",
			})
			return
		}
		body = string(bodyBytes)
	}

	// 生成请求ID
	requestID := uuid.New().String()

	// 构建 HttpMessage
	httpMessage := entity.HttpMessage{
		Type: "http_request", // 请求类型为 http_request
		ID:   requestID,      // 请求ID
		Data: entity.HttpMessageData{
			Method:  method,                  // 请求方法
			Url:     proxyHost + requestPath, // 请求URL
			Headers: headers,                 // 请求头
			Body:    body,                    // 请求体
			Timeout: 180,                     // 请求超时时间
		},
	}

	// 构建 HTTPReq
	httpReq := &v1.HTTPReq{
		NodeID:      nodeID,
		HttpMessage: httpMessage,
	}

	// 调用逻辑层执行HTTP请求
	result, err := logichttp.New().HTTP(ctx, httpReq)
	if err != nil {
		g.Log().Errorf(ctx, "执行HTTP请求失败: %v", err)
		r.Response.Status = http.StatusInternalServerError
		r.Response.WriteJson(g.Map{
			"error": err.Error(),
		})
		return
	}

	// 设置响应状态码
	if result.Data.StatusCode > 0 {
		r.Response.Status = result.Data.StatusCode
	} else {
		r.Response.Status = http.StatusOK
	}

	// 设置响应头
	if result.Data.Headers != nil {
		for key, value := range result.Data.Headers {
			r.Response.Header().Set(key, value)
		}
	}

	// 设置响应体
	if result.Data.Body != "" {
		r.Response.Write(result.Data.Body)
	} else {
		r.Response.WriteJson(g.Map{
			"status":     result.Data.StatusCode,
			"statusText": result.Data.StatusText,
			"headers":    result.Data.Headers,
			"body":       result.Data.Body,
		})
	}
}
