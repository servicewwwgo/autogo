package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// HandleJSONRPCReq MCP JSON-RPC 请求
type HandleJSONRPCReq struct {
	g.Meta `path:"/mcp" tags:"MCP" method:"post" summary:"处理 MCP JSON-RPC 请求"`
}

// HandleJSONRPCRes MCP JSON-RPC 响应
type HandleJSONRPCRes struct {
	g.Meta `mime:"application/json" example:"string"`
}

// HealthCheckReq MCP 健康检查请求
type HealthCheckReq struct {
	g.Meta `path:"/mcp/health" tags:"MCP" method:"get" summary:"MCP 服务健康检查"`
}

// HealthCheckRes MCP 健康检查响应
type HealthCheckRes struct {
	g.Meta `mime:"application/json" example:"string"`
}

// RootReq 根路径请求
type RootReq struct {
	g.Meta `path:"/" tags:"MCP" method:"get" summary:"根路径 - 服务信息"`
}

// RootRes 根路径响应
type RootRes struct {
	g.Meta `mime:"application/json" example:"string"`
}
