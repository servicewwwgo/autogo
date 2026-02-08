package mcp

import (
	"context"
	"encoding/json"
	"io"

	"autogo/api/mcp"
	v1 "autogo/api/mcp/v1"
	mcpServer "autogo/internal/mcp"

	"github.com/gogf/gf/v2/frame/g"
)

type ControllerV1 struct {
	server *mcpServer.Server
}

func NewV1() mcp.IMcpV1 {
	server := mcpServer.NewServer("AutoGo MCP Server", "1.0.0")

	// 初始化服务器（自动注册所有工具）
	ctx := context.Background()
	if err := server.Initialize(ctx); err != nil {
		g.Log().Error(ctx, "初始化 MCP 服务器失败:", err)
	}

	return &ControllerV1{
		server: server,
	}
}

func (c *ControllerV1) HandleJSONRPC(ctx context.Context, req *v1.HandleJSONRPCReq) (res *v1.HandleJSONRPCRes, err error) {
	r := g.RequestFromCtx(ctx)

	// 读取请求体
	body, err := io.ReadAll(r.Body)
	if err != nil {
		g.Log().Error(ctx, "读取请求体失败:", err)
		// 返回 JSON-RPC 格式的错误响应
		errorResp := `{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"解析错误","data":"无法读取请求体"}}`
		r.Response.Header().Set("Content-Type", "application/json")
		r.Response.Write(errorResp)
		return &v1.HandleJSONRPCRes{}, nil
	}

	// 处理 JSON-RPC 请求
	responseBody, err := c.server.ProcessJSONRPC(ctx, body)
	if err != nil {
		g.Log().Error(ctx, "处理 JSON-RPC 请求失败:", err)
		// 返回 JSON-RPC 格式的错误响应
		errorResp := `{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":"内部错误","data":"处理请求失败"}}`
		r.Response.Header().Set("Content-Type", "application/json")
		r.Response.Write(errorResp)
		return &v1.HandleJSONRPCRes{}, nil
	}

	// 设置响应头
	r.Response.Header().Set("Content-Type", "application/json")
	r.Response.Write(responseBody)

	return &v1.HandleJSONRPCRes{}, nil
}

func (c *ControllerV1) HealthCheck(ctx context.Context, req *v1.HealthCheckReq) (res *v1.HealthCheckRes, err error) {
	r := g.RequestFromCtx(ctx)

	// 获取已注册的工具列表
	tools := c.server.ListTools()

	// 构建健康检查响应
	healthResp := map[string]interface{}{
		"status":    "ok",
		"service":   "AutoGo MCP Server",
		"version":   "1.0.0",
		"protocol":  "2024-11-05",
		"tools":     len(tools),
		"endpoints": map[string]string{
			"jsonrpc": "/mcp (POST)",
			"health":  "/mcp/health (GET)",
		},
	}

	// 序列化为 JSON
	jsonData, err := json.Marshal(healthResp)
	if err != nil {
		g.Log().Error(ctx, "序列化健康检查响应失败:", err)
		r.Response.Header().Set("Content-Type", "application/json")
		r.Response.WriteString(`{"status":"error","message":"序列化响应失败"}`)
		return &v1.HealthCheckRes{}, nil
	}

	r.Response.Header().Set("Content-Type", "application/json")
	r.Response.Write(jsonData)

	return &v1.HealthCheckRes{}, nil
}

func (c *ControllerV1) Root(ctx context.Context, req *v1.RootReq) (res *v1.RootRes, err error) {
	r := g.RequestFromCtx(ctx)

	// 获取已注册的工具列表
	tools := c.server.ListTools()
	toolNames := make([]string, 0, len(tools))
	for _, tool := range tools {
		toolNames = append(toolNames, tool.Name)
	}

	// 构建根路径响应
	rootResp := map[string]interface{}{
		"service":   "AutoGo MCP Server",
		"version":   "1.0.0",
		"protocol":  "2024-11-05",
		"status":    "running",
		"tools":     toolNames,
		"endpoints": map[string]string{
			"jsonrpc": "/mcp (POST) - JSON-RPC 2.0 endpoint",
			"health":  "/mcp/health (GET) - Health check endpoint",
			"root":    "/ (GET) - Service information",
		},
		"description": "提供节点管理、指令执行、CDP命令、HTTP请求和日志管理等功能的 MCP 服务器",
	}

	// 序列化为 JSON
	jsonData, err := json.Marshal(rootResp)
	if err != nil {
		g.Log().Error(ctx, "序列化根路径响应失败:", err)
		r.Response.Header().Set("Content-Type", "application/json")
		r.Response.WriteString(`{"status":"error","message":"序列化响应失败"}`)
		return &v1.RootRes{}, nil
	}

	r.Response.Header().Set("Content-Type", "application/json")
	r.Response.Write(jsonData)

	return &v1.RootRes{}, nil
}
