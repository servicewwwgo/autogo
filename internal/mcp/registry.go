package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	v1cdp "autogo/api/cdp/v1"
	v1http "autogo/api/http/v1"
	v1instruction "autogo/api/instruction/v1"
	v1log "autogo/api/log/v1"
	v1node "autogo/api/node/v1"
	"autogo/internal/logic/cdp"
	"autogo/internal/logic/http"
	"autogo/internal/logic/instruction"
	"autogo/internal/logic/log"
	"autogo/internal/logic/node"
	"autogo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

// ToolRegistry 工具注册表
type ToolRegistry struct {
	tools map[string]*ToolInfo
}

var (
	registryOnce   sync.Once
	globalRegistry *ToolRegistry
)

// ToolInfo 工具信息
type ToolInfo struct {
	Tool    Tool
	Handler ToolHandler
}

// NewToolRegistry 创建工具注册表
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]*ToolInfo),
	}
}

// GetGlobalRegistry 获取全局工具注册表实例（单例模式）
func GetGlobalRegistry() *ToolRegistry {
	registryOnce.Do(func() {
		globalRegistry = NewToolRegistry()
	})
	return globalRegistry
}

// RegisterTool 注册工具
func (r *ToolRegistry) RegisterTool(name string, tool Tool, handler ToolHandler) {
	r.tools[name] = &ToolInfo{
		Tool:    tool,
		Handler: handler,
	}
}

// GetTool 获取工具
func (r *ToolRegistry) GetTool(name string) (*ToolInfo, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// ListTools 列出所有工具
func (r *ToolRegistry) ListTools() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, info := range r.tools {
		tools = append(tools, info.Tool)
	}
	return tools
}

// AutoRegisterTools 自动注册所有工具
func (r *ToolRegistry) AutoRegisterTools(ctx context.Context) error {
	// 注册节点管理工具
	if err := r.RegisterNodeTools(ctx); err != nil {
		return fmt.Errorf("注册节点工具失败: %w", err)
	}

	// 注册指令执行工具
	if err := r.RegisterInstructionTools(ctx); err != nil {
		return fmt.Errorf("注册指令工具失败: %w", err)
	}

	// 注册CDP命令工具
	if err := r.RegisterCDPTools(ctx); err != nil {
		return fmt.Errorf("注册CDP工具失败: %w", err)
	}

	// 注册HTTP请求工具
	if err := r.RegisterHTTPTools(ctx); err != nil {
		return fmt.Errorf("注册HTTP工具失败: %w", err)
	}

	// 注册日志管理工具
	if err := r.RegisterLogTools(ctx); err != nil {
		return fmt.Errorf("注册日志工具失败: %w", err)
	}

	g.Log().Info(ctx, fmt.Sprintf("成功注册 %d 个 MCP 工具", len(r.tools)))
	return nil
}

// RegisterNodeTools 注册节点管理工具
func (r *ToolRegistry) RegisterNodeTools(ctx context.Context) error {
	// 注册获取节点列表工具
	toolName := "autogo.node.list"
	tool := Tool{
		Name:        toolName,
		Description: "获取浏览器节点列表，支持分页查询。返回当前系统中已连接的所有浏览器节点信息。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"page": map[string]interface{}{
					"type":        "integer",
					"description": "页码，从1开始，默认为1",
					"default":     1,
				},
				"page_size": map[string]interface{}{
					"type":        "integer",
					"description": "每页大小，默认为10，最大为100",
					"default":     10,
					"minimum":     1,
					"maximum":     100,
				},
			},
		},
	}

	handler := func(ctx context.Context, params *CallToolParams) (*CallToolResult, error) {
		page := 1
		pageSize := 10

		if params.Arguments != nil {
			if p, ok := params.Arguments["page"].(float64); ok {
				page = int(p)
			}
			if ps, ok := params.Arguments["page_size"].(float64); ok {
				pageSize = int(ps)
			}
		}

		nodeLogic := node.New()
		result, err := nodeLogic.NodeList(ctx, &v1node.NodeListReq{
			Page:     page,
			PageSize: pageSize,
		})

		if err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("获取节点列表失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &CallToolResult{
			Content: []ContentItem{
				{Type: "text", Text: string(resultJSON)},
			},
			IsError: false,
		}, nil
	}

	r.RegisterTool(toolName, tool, handler)

	// 注册通过节点名称获取节点详情工具
	toolName2 := "autogo.node.getByName"
	tool2 := Tool{
		Name:        toolName2,
		Description: "通过节点名称获取节点详情。根据节点名称查询节点信息，支持模糊匹配。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"node_name": map[string]interface{}{
					"type":        "string",
					"description": "节点名称，用于查询节点详情",
				},
			},
			"required": []string{"node_name"},
		},
	}

	handler2 := func(ctx context.Context, params *CallToolParams) (*CallToolResult, error) {
		if params.Arguments == nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: arguments 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("arguments 参数不能为空")
		}

		nodeName, ok := params.Arguments["node_name"].(string)
		if !ok || nodeName == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: node_name 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("node_name 参数必须是非空字符串")
		}

		nodeLogic := node.New()
		result, err := nodeLogic.NodeDetailByName(ctx, &v1node.NodeDetailByNameReq{
			NodeName: nodeName,
		})

		if err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("获取节点详情失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &CallToolResult{
			Content: []ContentItem{
				{Type: "text", Text: string(resultJSON)},
			},
			IsError: false,
		}, nil
	}

	r.RegisterTool(toolName2, tool2, handler2)
	g.Log().Info(ctx, fmt.Sprintf("已注册节点管理工具: %s, %s", toolName, toolName2))
	return nil
}

// RegisterInstructionTools 注册指令执行工具
func (r *ToolRegistry) RegisterInstructionTools(ctx context.Context) error {
	// 注册执行指令工具
	toolName := "autogo.instruction.execute"
	tool := Tool{
		Name:        toolName,
		Description: "在指定节点上执行浏览器自动化指令列表。支持页面操作、元素查找、脚本执行等指令功能。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"node_id": map[string]interface{}{
					"type":        "string",
					"description": "节点ID，指定要在哪个节点上执行指令",
				},
				"instructions": map[string]interface{}{
					"type":        "array",
					"description": "指令列表，每个指令包含type、instructionId等字段",
					"items": map[string]interface{}{
						"type": "object",
					},
				},
			},
			"required": []string{"node_id", "instructions"},
		},
	}

	handler := func(ctx context.Context, params *CallToolParams) (*CallToolResult, error) {
		if params.Arguments == nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: arguments 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("arguments 参数不能为空")
		}

		nodeID, ok := params.Arguments["node_id"].(string)
		if !ok || nodeID == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: node_id 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("node_id 参数必须是非空字符串")
		}

		instructionsInterface, ok := params.Arguments["instructions"]
		if !ok {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: instructions 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("instructions 参数不能为空")
		}

		instructionsArray, ok := instructionsInterface.([]interface{})
		if !ok {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: instructions 参数必须是数组"},
				},
				IsError: true,
			}, fmt.Errorf("instructions 参数必须是数组")
		}

		instructions := make([]entity.Instruction, 0, len(instructionsArray))
		for _, inst := range instructionsArray {
			instBytes, _ := json.Marshal(inst)
			var instruction entity.Instruction
			if err := json.Unmarshal(instBytes, &instruction); err != nil {
				return &CallToolResult{
					Content: []ContentItem{
						{Type: "text", Text: fmt.Sprintf("错误: 解析指令失败: %v", err)},
					},
					IsError: true,
				}, err
			}
			instructions = append(instructions, instruction)
		}

		instructionLogic := instruction.New()
		result, err := instructionLogic.Instruction(ctx, &v1instruction.InstructionReq{
			NodeID:       nodeID,
			Instructions: instructions,
		})

		if err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("执行指令失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &CallToolResult{
			Content: []ContentItem{
				{Type: "text", Text: string(resultJSON)},
			},
			IsError: false,
		}, nil
	}

	r.RegisterTool(toolName, tool, handler)

	// 注册获取指令结果工具
	toolName2 := "autogo.instruction.getResult"
	tool2 := Tool{
		Name:        toolName2,
		Description: "根据指令ID获取指令执行结果。用于查询已执行指令的结果。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"instruction_id": map[string]interface{}{
					"type":        "string",
					"description": "指令ID，用于查询指令执行结果",
				},
			},
			"required": []string{"instruction_id"},
		},
	}

	handler2 := func(ctx context.Context, params *CallToolParams) (*CallToolResult, error) {
		if params.Arguments == nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: arguments 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("arguments 参数不能为空")
		}

		instructionID, ok := params.Arguments["instruction_id"].(string)
		if !ok || instructionID == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: instruction_id 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("instruction_id 参数必须是非空字符串")
		}

		instructionLogic := instruction.New()
		result, err := instructionLogic.GetResult(ctx, &v1instruction.GetResultReq{
			InstructionID: instructionID,
		})

		if err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("获取指令结果失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &CallToolResult{
			Content: []ContentItem{
				{Type: "text", Text: string(resultJSON)},
			},
			IsError: false,
		}, nil
	}

	r.RegisterTool(toolName2, tool2, handler2)
	g.Log().Info(ctx, fmt.Sprintf("已注册指令执行工具: %s, %s", toolName, toolName2))
	return nil
}

// RegisterCDPTools 注册CDP命令工具
func (r *ToolRegistry) RegisterCDPTools(ctx context.Context) error {
	toolName := "autogo.cdp.execute"
	tool := Tool{
		Name:        toolName,
		Description: "在指定节点上执行Chrome DevTools Protocol (CDP) 命令。支持页面操作、网络拦截、性能监控等CDP功能。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"node_id": map[string]interface{}{
					"type":        "string",
					"description": "节点ID，指定要在哪个节点上执行CDP命令",
				},
				"type": map[string]interface{}{
					"type":        "string",
					"description": "CDP命令类型",
				},
				"id": map[string]interface{}{
					"type":        "string",
					"description": "命令ID，用于标识命令执行结果",
				},
				"data": map[string]interface{}{
					"type":        "object",
					"description": "命令数据，包含CDP命令的具体参数",
				},
			},
			"required": []string{"node_id", "type", "id", "data"},
		},
	}

	handler := func(ctx context.Context, params *CallToolParams) (*CallToolResult, error) {
		if params.Arguments == nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: arguments 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("arguments 参数不能为空")
		}

		nodeID, ok := params.Arguments["node_id"].(string)
		if !ok || nodeID == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: node_id 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("node_id 参数必须是非空字符串")
		}

		cmdType, ok := params.Arguments["type"].(string)
		if !ok || cmdType == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: type 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("type 参数必须是非空字符串")
		}

		cmdID, ok := params.Arguments["id"].(string)
		if !ok || cmdID == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: id 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("id 参数必须是非空字符串")
		}

		dataInterface, ok := params.Arguments["data"]
		if !ok {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: data 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("data 参数不能为空")
		}

		dataBytes, _ := json.Marshal(dataInterface)
		var cmdData map[string]interface{}
		if err := json.Unmarshal(dataBytes, &cmdData); err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("错误: 解析data参数失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		cdpLogic := cdp.New()
		result, err := cdpLogic.CDP(ctx, &v1cdp.CDPReq{
			NodeID: nodeID,
			CDPCommand: entity.CDPCommand{
				Type: cmdType,
				ID:   cmdID,
				Data: cmdData,
			},
		})

		if err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("执行CDP命令失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &CallToolResult{
			Content: []ContentItem{
				{Type: "text", Text: string(resultJSON)},
			},
			IsError: false,
		}, nil
	}

	r.RegisterTool(toolName, tool, handler)
	g.Log().Info(ctx, fmt.Sprintf("已注册CDP命令工具: %s", toolName))
	return nil
}

// RegisterHTTPTools 注册HTTP请求工具
func (r *ToolRegistry) RegisterHTTPTools(ctx context.Context) error {
	toolName := "autogo.http.execute"
	tool := Tool{
		Name:        toolName,
		Description: "在指定节点上执行HTTP请求。支持所有HTTP方法（GET、POST、PUT、DELETE等），用于在节点环境中发起HTTP请求并返回响应。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"node_id": map[string]interface{}{
					"type":        "string",
					"description": "节点ID，指定要在哪个节点上执行HTTP请求",
				},
				"type": map[string]interface{}{
					"type":        "string",
					"description": "请求类型",
				},
				"id": map[string]interface{}{
					"type":        "string",
					"description": "请求ID，用于标识请求执行结果",
				},
				"data": map[string]interface{}{
					"type":        "object",
					"description": "请求数据，包含HTTP请求的具体参数（URL、方法、头部、 body等）",
				},
			},
			"required": []string{"node_id", "type", "id", "data"},
		},
	}

	handler := func(ctx context.Context, params *CallToolParams) (*CallToolResult, error) {
		if params.Arguments == nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: arguments 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("arguments 参数不能为空")
		}

		nodeID, ok := params.Arguments["node_id"].(string)
		if !ok || nodeID == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: node_id 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("node_id 参数必须是非空字符串")
		}

		reqType, ok := params.Arguments["type"].(string)
		if !ok || reqType == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: type 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("type 参数必须是非空字符串")
		}

		reqID, ok := params.Arguments["id"].(string)
		if !ok || reqID == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: id 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("id 参数必须是非空字符串")
		}

		dataInterface, ok := params.Arguments["data"]
		if !ok {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: data 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("data 参数不能为空")
		}

		dataBytes, _ := json.Marshal(dataInterface)
		var reqData entity.HttpMessageData
		if err := json.Unmarshal(dataBytes, &reqData); err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("错误: 解析data参数失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		httpLogic := http.New()
		result, err := httpLogic.HTTP(ctx, &v1http.HTTPReq{
			NodeID: nodeID,
			HttpMessage: entity.HttpMessage{
				Type: reqType,
				ID:   reqID,
				Data: reqData,
			},
		})

		if err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("执行HTTP请求失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &CallToolResult{
			Content: []ContentItem{
				{Type: "text", Text: string(resultJSON)},
			},
			IsError: false,
		}, nil
	}

	r.RegisterTool(toolName, tool, handler)
	g.Log().Info(ctx, fmt.Sprintf("已注册HTTP请求工具: %s", toolName))
	return nil
}

// RegisterLogTools 注册日志管理工具
func (r *ToolRegistry) RegisterLogTools(ctx context.Context) error {
	// 注册获取日志列表工具
	toolName := "autogo.log.list"
	tool := Tool{
		Name:        toolName,
		Description: "获取指定节点的日志列表。返回节点的所有日志条目，按时间顺序排列。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"node_id": map[string]interface{}{
					"type":        "string",
					"description": "节点ID，用于查询该节点的日志",
				},
			},
			"required": []string{"node_id"},
		},
	}

	handler := func(ctx context.Context, params *CallToolParams) (*CallToolResult, error) {
		if params.Arguments == nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: arguments 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("arguments 参数不能为空")
		}

		nodeID, ok := params.Arguments["node_id"].(string)
		if !ok || nodeID == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: node_id 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("node_id 参数必须是非空字符串")
		}

		logLogic := log.New()
		result, err := logLogic.LogList(ctx, &v1log.LogListReq{
			NodeID: nodeID,
		})

		if err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("获取日志列表失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &CallToolResult{
			Content: []ContentItem{
				{Type: "text", Text: string(resultJSON)},
			},
			IsError: false,
		}, nil
	}

	r.RegisterTool(toolName, tool, handler)

	// 注册开启/关闭节点日志输出工具
	toolName2 := "autogo.log.enable"
	tool2 := Tool{
		Name:        toolName2,
		Description: "开启或关闭指定节点的日志输出。控制节点是否向服务器发送日志消息，用于动态控制日志传输，减少不必要的网络流量。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"node_id": map[string]interface{}{
					"type":        "string",
					"description": "节点ID，用于指定要控制的节点",
				},
				"enable": map[string]interface{}{
					"type":        "boolean",
					"description": "是否开启日志输出，true表示开启，false表示关闭",
				},
			},
			"required": []string{"node_id", "enable"},
		},
	}

	handler2 := func(ctx context.Context, params *CallToolParams) (*CallToolResult, error) {
		if params.Arguments == nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: arguments 参数不能为空"},
				},
				IsError: true,
			}, fmt.Errorf("arguments 参数不能为空")
		}

		nodeID, ok := params.Arguments["node_id"].(string)
		if !ok || nodeID == "" {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: node_id 参数必须是非空字符串"},
				},
				IsError: true,
			}, fmt.Errorf("node_id 参数必须是非空字符串")
		}

		enable, ok := params.Arguments["enable"].(bool)
		if !ok {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: "错误: enable 参数必须是布尔值"},
				},
				IsError: true,
			}, fmt.Errorf("enable 参数必须是布尔值")
		}

		logLogic := log.New()
		result, err := logLogic.LogEnable(ctx, &v1log.LogEnableReq{
			NodeID: nodeID,
			Enable: enable,
		})

		if err != nil {
			return &CallToolResult{
				Content: []ContentItem{
					{Type: "text", Text: fmt.Sprintf("开启/关闭节点日志输出失败: %v", err)},
				},
				IsError: true,
			}, err
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &CallToolResult{
			Content: []ContentItem{
				{Type: "text", Text: string(resultJSON)},
			},
			IsError: false,
		}, nil
	}

	r.RegisterTool(toolName2, tool2, handler2)
	g.Log().Info(ctx, fmt.Sprintf("已注册日志管理工具: %s, %s", toolName, toolName2))
	return nil
}
