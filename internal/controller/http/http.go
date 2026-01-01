// Package http 实现了HTTP请求执行相关的控制器
// 控制器层负责接收HTTP请求，调用逻辑层处理业务，并返回响应
package http

import (
	"context"
	"io"
	"net/http"
	"strings"

	apihttp "node/api/http"
	v1 "node/api/http/v1"
	logichttp "node/internal/logic/http"
	"node/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
)

// ControllerV1 是HTTP请求控制器V1版本，实现了HTTP请求执行相关的API接口
// 该控制器负责处理HTTP请求执行的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的HTTP请求控制器V1实例
// 返回实现了IHTTPV1接口的控制器实例，用于处理HTTP请求执行的HTTP请求
func NewV1() apihttp.IHTTPV1 {
	return &ControllerV1{}
}

// HTTP 处理执行HTTP请求的HTTP请求
// 接收HTTP请求，调用逻辑层在指定节点上执行HTTP请求，并返回执行结果
// ctx: 请求上下文，包含请求信息和取消信号
// req: 执行HTTP请求的请求参数，包含节点ID和HTTP请求信息
// 返回值: res是HTTP请求执行结果响应，包含请求执行结果；err是错误信息（如果有）
func (c *ControllerV1) HTTP(ctx context.Context, req *v1.HTTPReq) (res *v1.HTTPRes, err error) {
	g.Log().Infof(ctx, "收到执行HTTP请求请求: node_id=%s, type=%s, id=%s", req.NodeID, req.Type, req.ID)
	return logichttp.New().HTTP(ctx, req)
}

// HTTPProxy 处理HTTP代理请求
// 接收用户的HTTP请求，将其转换为HttpMessage并通过WebSocket发送给节点执行
// 然后等待执行结果并返回给用户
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
	// Body 类型为 any，需要类型断言或类型检查
	if result.Data.Body != nil {
		// 如果 Body 是字符串，直接写入
		if bodyStr, ok := result.Data.Body.(string); ok && bodyStr != "" {
			r.Response.Write(bodyStr)
		} else {
			// 否则作为 JSON 返回
			r.Response.WriteJson(g.Map{
				"status":     result.Data.StatusCode,
				"statusText": result.Data.StatusText,
				"headers":    result.Data.Headers,
				"body":       result.Data.Body,
			})
		}
	} else {
		r.Response.WriteJson(g.Map{
			"status":     result.Data.StatusCode,
			"statusText": result.Data.StatusText,
			"headers":    result.Data.Headers,
			"body":       result.Data.Body,
		})
	}
}
