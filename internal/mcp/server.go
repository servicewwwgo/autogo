package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

// Server MCP 服务器
type Server struct {
	registry *ToolRegistry
	version  string
	name     string
}

// NewServer 创建 MCP 服务器实例
func NewServer(name, version string) *Server {
	return &Server{
		registry: GetGlobalRegistry(),
		version:  version,
		name:     name,
	}
}

// Initialize 初始化注册表
func (s *Server) Initialize(ctx context.Context) error {
	return s.registry.AutoRegisterTools(ctx)
}

// ListTools 列出所有已注册的工具
func (s *Server) ListTools() []Tool {
	return s.registry.ListTools()
}

// HandleRequest 处理 JSON-RPC 请求
func (s *Server) HandleRequest(ctx context.Context, req *JSONRPCRequest) (*JSONRPCResponse, error) {
	// 根据方法名路由到对应的处理函数
	switch req.Method {
	case "initialize":
		return s.handleInitialize(ctx, req)
	case "tools/list":
		return s.handleToolsList(ctx, req)
	case "tools/call":
		return s.handleToolsCall(ctx, req)
	default:
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    -32601,
				Message: fmt.Sprintf("方法 '%s' 未找到", req.Method),
			},
		}, nil
	}
}

// handleInitialize 处理 initialize 请求
func (s *Server) handleInitialize(_ context.Context, req *JSONRPCRequest) (*JSONRPCResponse, error) {
	result := InitializeResult{
		ProtocolVersion: "2024-11-05",
		Capabilities: &ServerCapabilities{
			Tools: &ToolsCapability{
				ListChanged: false,
			},
		},
		ServerInfo: &ServerInfo{
			Name:    s.name,
			Version: s.version,
		},
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}, nil
}

// handleToolsList 处理 tools/list 请求
func (s *Server) handleToolsList(_ context.Context, req *JSONRPCRequest) (*JSONRPCResponse, error) {
	tools := s.registry.ListTools()
	result := ToolsListResult{
		Tools: tools,
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}, nil
}

// handleToolsCall 处理 tools/call 请求
func (s *Server) handleToolsCall(ctx context.Context, req *JSONRPCRequest) (*JSONRPCResponse, error) {
	// 解析参数
	paramsBytes, err := json.Marshal(req.Params)
	if err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    -32602,
				Message: "无效的参数",
				Data:    err.Error(),
			},
		}, nil
	}

	var params CallToolParams
	if err := json.Unmarshal(paramsBytes, &params); err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    -32602,
				Message: "无效的参数",
				Data:    err.Error(),
			},
		}, nil
	}

	// 获取工具
	toolInfo, ok := s.registry.GetTool(params.Name)
	if !ok {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    -32601,
				Message: fmt.Sprintf("工具 '%s' 未找到", params.Name),
			},
		}, nil
	}

	// 调用工具处理器
	result, err := toolInfo.Handler(ctx, &params)
	if err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    -32000,
				Message: "工具执行失败",
				Data:    err.Error(),
			},
		}, nil
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}, nil
}

// ProcessJSONRPC 处理 JSON-RPC 请求（从 HTTP 请求体）
func (s *Server) ProcessJSONRPC(ctx context.Context, requestBody []byte) ([]byte, error) {
	// 解析请求
	var req JSONRPCRequest
	if err := json.Unmarshal(requestBody, &req); err != nil {
		// 如果解析失败，返回错误响应
		errorResp := JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error: &RPCError{
				Code:    -32700,
				Message: "解析错误",
				Data:    err.Error(),
			},
		}
		return json.Marshal(errorResp)
	}

	// 处理请求
	resp, err := s.HandleRequest(ctx, &req)
	if err != nil {
		errorResp := JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    -32603,
				Message: "内部错误",
				Data:    err.Error(),
			},
		}
		return json.Marshal(errorResp)
	}

	// 返回响应
	return json.Marshal(resp)
}
