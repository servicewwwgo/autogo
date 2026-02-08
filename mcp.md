# AutoGo MCP 服务使用指南

## 目录

- [简介](#简介)
- [快速开始](#快速开始)
- [认证配置](#认证配置)
- [MCP 客户端配置 (mcp.json)](#mcp-客户端配置-mcpjson)
- [API 端点](#api-端点)
- [MCP 协议](#mcp-协议)
- [可用工具](#可用工具)
- [使用示例](#使用示例)
- [错误处理](#错误处理)
- [常见问题](#常见问题)

## 简介

AutoGo MCP (Model Context Protocol) 服务提供了基于 JSON-RPC 2.0 协议的浏览器自动化功能接口。通过 MCP 协议，您可以：

- 管理浏览器节点
- 执行浏览器自动化指令
- 执行 Chrome DevTools Protocol (CDP) 命令
- 在浏览器环境中执行 HTTP 请求
- 查询节点日志
- 控制节点日志输出

MCP 协议版本：`2024-11-05`

## 快速开始

### 1. 启动 AutoGo 服务

确保 AutoGo 服务已启动并运行在默认端口 80（或您配置的端口）。

### 2. 配置认证 Token

编辑 `manifest/config/config.yaml` 文件，添加您的认证 token：

```yaml
jwt:
  node_tokens:
    your_token_here: "session_001"
```

### 3. 测试连接

使用 curl 测试 MCP 服务是否可用：

```bash
curl -X GET http://localhost/mcp/health \
  -H "Authorization: Bearer your_token_here"
```

## 认证配置

MCP 服务使用 JWT token 认证，支持以下三种方式传递 token：

### 方式 1: Authorization Header (推荐)

```bash
Authorization: Bearer <your_token>
```

### 方式 2: X-Auth-Token Header

```bash
X-Auth-Token: <your_token>
```

### 方式 3: Token Header

```bash
Token: <your_token>
```

### 配置 Token

在 `manifest/config/config.yaml` 中配置：

```yaml
jwt:
  node_tokens:
    rjxu1QtB8z_N-WmeIHFEvmTAMmCyyseStW_UPrMzgk: "session_001"
    your_another_token: "session_002"
```

**注意：**
- Token 必须完全匹配，区分大小写
- 如果配置文件中没有配置任何 token，所有请求都会被拒绝
- 生产环境必须配置 token 以确保安全性

## MCP 客户端配置 (mcp.json)

对于支持 MCP 协议的客户端（如 Claude Desktop、Cursor IDE 等），您需要创建或编辑 `mcp.json` 配置文件来连接 AutoGo MCP 服务。

### 配置文件位置

不同客户端的配置文件位置可能不同：

- **Claude Desktop (macOS)**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Claude Desktop (Windows)**: `%APPDATA%\Claude\claude_desktop_config.json`
- **Cursor IDE**: `.cursor/mcp.json` 或项目根目录下的 `.cursor/mcp.json`

### HTTP 传输配置示例

由于 AutoGo MCP 服务通过 HTTP 提供，您需要使用支持 HTTP 传输的 MCP 客户端。以下是配置示例：

#### 示例 1: 基础配置

```json
{
  "mcpServers": {
    "autogo": {
      "url": "http://localhost/mcp",
      "transport": "http",
      "headers": {
        "Authorization": "Bearer rjxu1QtB8z_N-WmeIHFEvmTAMmCyyseStW_UPrMzgk"
      }
    }
  }
}
```

#### 示例 2: 使用环境变量配置 Token

```json
{
  "mcpServers": {
    "autogo": {
      "url": "http://localhost/mcp",
      "transport": "http",
      "headers": {
        "Authorization": "Bearer ${AUTOGO_MCP_TOKEN}"
      }
    }
  }
}
```

#### 示例 3: 自定义端口配置

如果您的 AutoGo 服务运行在非默认端口，需要修改 URL：

```json
{
  "mcpServers": {
    "autogo": {
      "url": "http://localhost:8080/mcp",
      "transport": "http",
      "headers": {
        "Authorization": "Bearer your_token_here"
      }
    }
  }
}
```

#### 示例 4: 使用 X-Auth-Token Header

```json
{
  "mcpServers": {
    "autogo": {
      "url": "http://localhost/mcp",
      "transport": "http",
      "headers": {
        "X-Auth-Token": "rjxu1QtB8z_N-WmeIHFEvmTAMmCyyseStW_UPrMzgk"
      }
    }
  }
}
```

#### 示例 5: 使用 Token Header

```json
{
  "mcpServers": {
    "autogo": {
      "url": "http://localhost/mcp",
      "transport": "http",
      "headers": {
        "Token": "rjxu1QtB8z_N-WmeIHFEvmTAMmCyyseStW_UPrMzgk"
      }
    }
  }
}
```

#### 示例 6: 远程服务器配置

如果 AutoGo 服务部署在远程服务器上：

```json
{
  "mcpServers": {
    "autogo": {
      "url": "https://your-domain.com/mcp",
      "transport": "http",
      "headers": {
        "Authorization": "Bearer your_token_here"
      }
    }
  }
}
```

#### 示例 7: 多个 MCP 服务器配置

如果您的客户端需要连接多个 MCP 服务器：

```json
{
  "mcpServers": {
    "autogo": {
      "url": "http://localhost/mcp",
      "transport": "http",
      "headers": {
        "Authorization": "Bearer autogo_token_here"
      }
    },
    "other-server": {
      "url": "http://localhost:3000/mcp",
      "transport": "http",
      "headers": {
        "Authorization": "Bearer other_token_here"
      }
    }
  }
}
```

### 配置说明

| 字段 | 类型 | 必需 | 说明 |
|------|------|------|------|
| `mcpServers` | object | 是 | MCP 服务器配置对象 |
| `autogo` | object | 是 | AutoGo MCP 服务器配置（键名可自定义） |
| `url` | string | 是 | MCP 服务的完整 URL，格式：`http(s)://host:port/mcp` |
| `transport` | string | 是 | 传输方式，对于 HTTP 服务应设置为 `"http"` |
| `headers` | object | 是 | HTTP 请求头，必须包含认证 token |

### 认证 Header 选项

您可以使用以下三种方式之一配置认证：

1. **Authorization Header (推荐)**:
   ```json
   "headers": {
     "Authorization": "Bearer your_token_here"
   }
   ```

2. **X-Auth-Token Header**:
   ```json
   "headers": {
     "X-Auth-Token": "your_token_here"
   }
   ```

3. **Token Header**:
   ```json
   "headers": {
     "Token": "your_token_here"
   }
   ```

### 验证配置

配置完成后，重启您的 MCP 客户端，然后：

1. 检查客户端日志，确认连接成功
2. 尝试调用 `tools/list` 方法查看可用工具
3. 如果连接失败，检查：
   - URL 是否正确
   - Token 是否有效
   - AutoGo 服务是否正在运行
   - 网络连接是否正常

### 注意事项

1. **安全性**: 
   - 不要将包含真实 token 的 `mcp.json` 文件提交到版本控制系统
   - 考虑使用环境变量来存储敏感信息
   - 定期轮换 token

2. **URL 格式**:
   - 确保 URL 包含完整的路径 `/mcp`
   - 如果使用 HTTPS，确保证书有效

3. **端口配置**:
   - 默认端口是 80（HTTP）或 443（HTTPS）
   - 如果使用自定义端口，必须在 URL 中指定

4. **客户端兼容性**:
   - 不同客户端对 HTTP 传输的支持可能不同
   - 某些客户端可能需要额外的配置或插件
   - 请参考您使用的客户端文档

## API 端点

### 1. JSON-RPC 端点

**端点：** `POST /mcp`

**描述：** 主要的 MCP JSON-RPC 2.0 协议端点，用于所有 MCP 操作。

**请求头：**
```
Content-Type: application/json
Authorization: Bearer <your_token>
```

### 2. 健康检查端点

**端点：** `GET /mcp/health`

**描述：** 检查 MCP 服务健康状态，返回服务信息和可用工具数量。

**请求头：**
```
Authorization: Bearer <your_token>
```

**响应示例：**
```json
{
  "status": "ok",
  "service": "AutoGo MCP Server",
  "version": "1.0.0",
  "protocol": "2024-11-05",
  "tools": 8,
  "endpoints": {
    "jsonrpc": "/mcp (POST)",
    "health": "/mcp/health (GET)"
  }
}
```

### 3. 根路径端点

**端点：** `GET /`

**描述：** 获取服务基本信息和可用工具列表。

**请求头：**
```
Authorization: Bearer <your_token>
```

## MCP 协议

AutoGo MCP 服务实现了标准的 MCP 协议，支持以下 JSON-RPC 方法：

### initialize

初始化 MCP 连接，返回服务器能力和信息。

**请求：**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "initialize",
  "params": {
    "protocolVersion": "2024-11-05",
    "capabilities": {},
    "clientInfo": {
      "name": "My Client",
      "version": "1.0.0"
    }
  }
}
```

**响应：**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "protocolVersion": "2024-11-05",
    "capabilities": {
      "tools": {
        "listChanged": false
      }
    },
    "serverInfo": {
      "name": "AutoGo MCP Server",
      "version": "1.0.0"
    }
  }
}
```

### tools/list

列出所有可用的工具。

**请求：**
```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/list",
  "params": {}
}
```

**响应：**
```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "result": {
    "tools": [
      {
        "name": "autogo.node.list",
        "description": "获取浏览器节点列表，支持分页查询。返回当前系统中已连接的所有浏览器节点信息。",
        "inputSchema": {
          "type": "object",
          "properties": {
            "page": {
              "type": "integer",
              "description": "页码，从1开始，默认为1",
              "default": 1
            },
            "page_size": {
              "type": "integer",
              "description": "每页大小，默认为10，最大为100",
              "default": 10,
              "minimum": 1,
              "maximum": 100
            }
          }
        }
      }
      // ... 更多工具
    ]
  }
}
```

### tools/call

调用指定的工具。

**请求：**
```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "autogo.node.list",
    "arguments": {
      "page": 1,
      "page_size": 10
    }
  }
}
```

**响应：**
```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\n  \"list\": [...],\n  \"total\": 5\n}"
      }
    ],
    "isError": false
  }
}
```

## 可用工具

### 节点管理工具

#### autogo.node.list

获取浏览器节点列表，支持分页查询。

**参数：**
- `page` (integer, 可选): 页码，从1开始，默认为1
- `page_size` (integer, 可选): 每页大小，默认为10，最大为100

**示例：**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "autogo.node.list",
    "arguments": {
      "page": 1,
      "page_size": 10
    }
  }
}
```

#### autogo.node.getByName

通过节点名称获取节点详情。

**参数：**
- `node_name` (string, 必需): 节点名称

**示例：**
```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "autogo.node.getByName",
    "arguments": {
      "node_name": "my-browser-node"
    }
  }
}
```

### 指令执行工具

#### autogo.instruction.execute

在指定节点上执行浏览器自动化指令列表。

**参数：**
- `node_id` (string, 必需): 节点ID
- `instructions` (array, 必需): 指令列表，每个指令包含 type、instructionId 等字段

**示例：**
```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "autogo.instruction.execute",
    "arguments": {
      "node_id": "node_123",
      "instructions": [
        {
          "type": "navigate",
          "instructionId": "inst_001",
          "url": "https://example.com"
        },
        {
          "type": "click",
          "instructionId": "inst_002",
          "selector": "#submit-button"
        }
      ]
    }
  }
}
```

#### autogo.instruction.getResult

根据指令ID获取指令执行结果。

**参数：**
- `instruction_id` (string, 必需): 指令ID

**示例：**
```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "autogo.instruction.getResult",
    "arguments": {
      "instruction_id": "inst_001"
    }
  }
}
```

### CDP 命令工具

#### autogo.cdp.execute

在指定节点上执行 Chrome DevTools Protocol (CDP) 命令。

**参数：**
- `node_id` (string, 必需): 节点ID
- `type` (string, 必需): CDP命令类型
- `id` (string, 必需): 命令ID，用于标识命令执行结果
- `data` (object, 必需): 命令数据，包含CDP命令的具体参数

**示例：**
```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "method": "tools/call",
  "params": {
    "name": "autogo.cdp.execute",
    "arguments": {
      "node_id": "node_123",
      "type": "Page.navigate",
      "id": "cdp_001",
      "data": {
        "url": "https://example.com"
      }
    }
  }
}
```

### HTTP 请求工具

#### autogo.http.execute

在指定节点上执行HTTP请求。

**参数：**
- `node_id` (string, 必需): 节点ID
- `type` (string, 必需): 请求类型
- `id` (string, 必需): 请求ID，用于标识请求执行结果
- `data` (object, 必需): 请求数据，包含HTTP请求的具体参数（URL、方法、头部、body等）

**示例：**
```json
{
  "jsonrpc": "2.0",
  "id": 6,
  "method": "tools/call",
  "params": {
    "name": "autogo.http.execute",
    "arguments": {
      "node_id": "node_123",
      "type": "request",
      "id": "http_001",
      "data": {
        "url": "https://api.example.com/data",
        "method": "POST",
        "headers": {
          "Content-Type": "application/json"
        },
        "body": "{\"key\":\"value\"}"
      }
    }
  }
}
```

### 日志管理工具

#### autogo.log.list

获取指定节点的日志列表。

**参数：**
- `node_id` (string, 必需): 节点ID

**示例：**
```json
{
  "jsonrpc": "2.0",
  "id": 7,
  "method": "tools/call",
  "params": {
    "name": "autogo.log.list",
    "arguments": {
      "node_id": "node_123"
    }
  }
}
```

#### autogo.log.enable

开启或关闭指定节点的日志输出。控制节点是否向服务器发送日志消息，用于动态控制日志传输，减少不必要的网络流量。

**参数：**
- `node_id` (string, 必需): 节点ID，用于指定要控制的节点
- `enable` (boolean, 必需): 是否开启日志输出，`true` 表示开启，`false` 表示关闭

**示例 - 开启日志输出：**
```json
{
  "jsonrpc": "2.0",
  "id": 8,
  "method": "tools/call",
  "params": {
    "name": "autogo.log.enable",
    "arguments": {
      "node_id": "node_123",
      "enable": true
    }
  }
}
```

**示例 - 关闭日志输出：**
```json
{
  "jsonrpc": "2.0",
  "id": 9,
  "method": "tools/call",
  "params": {
    "name": "autogo.log.enable",
    "arguments": {
      "node_id": "node_123",
      "enable": false
    }
  }
}
```

**响应示例：**
```json
{
  "jsonrpc": "2.0",
  "id": 8,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\n  \"message\": \"日志输出已开启\"\n}"
      }
    ],
    "isError": false
  }
}
```

**注意事项：**
- 节点必须在线，否则会返回错误
- 消息通过 WebSocket 异步发送，客户端收到后会立即生效
- 关闭日志输出可以减少网络流量，提高系统性能
- 开启日志输出后，节点会开始向服务器发送日志消息，可以通过 `autogo.log.list` 查询日志

## 使用示例

### 完整工作流示例

以下示例展示了如何使用 MCP 服务完成一个完整的浏览器自动化任务：

#### 步骤 1: 初始化连接

```bash
curl -X POST http://localhost/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_token_here" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {
      "protocolVersion": "2024-11-05",
      "capabilities": {},
      "clientInfo": {
        "name": "My Client",
        "version": "1.0.0"
      }
    }
  }'
```

#### 步骤 2: 列出可用工具

```bash
curl -X POST http://localhost/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_token_here" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/list",
    "params": {}
  }'
```

#### 步骤 3: 获取节点列表

```bash
curl -X POST http://localhost/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_token_here" \
  -d '{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
      "name": "autogo.node.list",
      "arguments": {
        "page": 1,
        "page_size": 10
      }
    }
  }'
```

#### 步骤 4: 执行浏览器指令

```bash
curl -X POST http://localhost/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_token_here" \
  -d '{
    "jsonrpc": "2.0",
    "id": 4,
    "method": "tools/call",
    "params": {
      "name": "autogo.instruction.execute",
      "arguments": {
        "node_id": "node_123",
        "instructions": [
          {
            "type": "navigate",
            "instructionId": "inst_001",
            "url": "https://example.com"
          }
        ]
      }
    }
  }'
```

#### 步骤 5: 查询执行结果

```bash
curl -X POST http://localhost/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_token_here" \
  -d '{
    "jsonrpc": "2.0",
    "id": 5,
    "method": "tools/call",
    "params": {
      "name": "autogo.instruction.getResult",
      "arguments": {
        "instruction_id": "inst_001"
      }
    }
  }'
```

### Python 客户端示例

```python
import requests
import json

class AutoGoMCPClient:
    def __init__(self, base_url, token):
        self.base_url = base_url
        self.headers = {
            "Content-Type": "application/json",
            "Authorization": f"Bearer {token}"
        }
        self.request_id = 1
    
    def _call(self, method, params=None):
        payload = {
            "jsonrpc": "2.0",
            "id": self.request_id,
            "method": method,
            "params": params or {}
        }
        self.request_id += 1
        
        response = requests.post(
            f"{self.base_url}/mcp",
            headers=self.headers,
            json=payload
        )
        return response.json()
    
    def initialize(self):
        return self._call("initialize", {
            "protocolVersion": "2024-11-05",
            "capabilities": {},
            "clientInfo": {
                "name": "Python Client",
                "version": "1.0.0"
            }
        })
    
    def list_tools(self):
        return self._call("tools/list")
    
    def call_tool(self, tool_name, arguments):
        return self._call("tools/call", {
            "name": tool_name,
            "arguments": arguments
        })
    
    def list_nodes(self, page=1, page_size=10):
        return self.call_tool("autogo.node.list", {
            "page": page,
            "page_size": page_size
        })
    
    def execute_instruction(self, node_id, instructions):
        return self.call_tool("autogo.instruction.execute", {
            "node_id": node_id,
            "instructions": instructions
        })

# 使用示例
client = AutoGoMCPClient("http://localhost", "your_token_here")

# 初始化
client.initialize()

# 列出工具
tools = client.list_tools()
print(json.dumps(tools, indent=2))

# 获取节点列表
nodes = client.list_nodes()
print(json.dumps(nodes, indent=2))

# 执行指令
result = client.execute_instruction("node_123", [
    {
        "type": "navigate",
        "instructionId": "inst_001",
        "url": "https://example.com"
    }
])
print(json.dumps(result, indent=2))
```

### JavaScript/Node.js 客户端示例

```javascript
class AutoGoMCPClient {
    constructor(baseUrl, token) {
        this.baseUrl = baseUrl;
        this.token = token;
        this.requestId = 1;
    }
    
    async call(method, params = {}) {
        const response = await fetch(`${this.baseUrl}/mcp`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${this.token}`
            },
            body: JSON.stringify({
                jsonrpc: '2.0',
                id: this.requestId++,
                method: method,
                params: params
            })
        });
        
        return await response.json();
    }
    
    async initialize() {
        return this.call('initialize', {
            protocolVersion: '2024-11-05',
            capabilities: {},
            clientInfo: {
                name: 'JavaScript Client',
                version: '1.0.0'
            }
        });
    }
    
    async listTools() {
        return this.call('tools/list');
    }
    
    async callTool(toolName, arguments) {
        return this.call('tools/call', {
            name: toolName,
            arguments: arguments
        });
    }
    
    async listNodes(page = 1, pageSize = 10) {
        return this.callTool('autogo.node.list', {
            page: page,
            page_size: pageSize
        });
    }
    
    async executeInstruction(nodeId, instructions) {
        return this.callTool('autogo.instruction.execute', {
            node_id: nodeId,
            instructions: instructions
        });
    }
}

// 使用示例
const client = new AutoGoMCPClient('http://localhost', 'your_token_here');

(async () => {
    // 初始化
    await client.initialize();
    
    // 列出工具
    const tools = await client.listTools();
    console.log(JSON.stringify(tools, null, 2));
    
    // 获取节点列表
    const nodes = await client.listNodes();
    console.log(JSON.stringify(nodes, null, 2));
    
    // 执行指令
    const result = await client.executeInstruction('node_123', [
        {
            type: 'navigate',
            instructionId: 'inst_001',
            url: 'https://example.com'
        }
    ]);
    console.log(JSON.stringify(result, null, 2));
})();
```

## 错误处理

### 错误响应格式

MCP 服务使用标准的 JSON-RPC 2.0 错误格式：

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "error": {
    "code": -32601,
    "message": "方法 'unknown_method' 未找到",
    "data": null
  }
}
```

### 常见错误代码

| 错误代码 | 说明 |
|---------|------|
| -32700 | 解析错误：JSON格式无效 |
| -32600 | 无效请求：请求格式不正确 |
| -32601 | 方法未找到：请求的方法不存在 |
| -32602 | 无效参数：参数格式或值不正确 |
| -32603 | 内部错误：服务器内部处理错误 |
| -32000 | 工具执行失败：工具执行时发生错误 |
| 401 | 未授权：Token认证失败 |

### 认证错误示例

如果 token 无效或缺失，会返回 HTTP 401 错误：

```bash
HTTP/1.1 401 Unauthorized
Content-Type: text/plain

Unauthorized: Invalid token
```

### 工具执行错误示例

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "error": {
    "code": -32000,
    "message": "工具执行失败",
    "data": "节点 'node_123' 不存在"
  }
}
```

## 常见问题

### Q1: 如何获取认证 token？

A: Token 需要在 `manifest/config/config.yaml` 文件中配置。您可以生成一个随机字符串作为 token，并将其添加到 `jwt.node_tokens` 配置中。

### Q2: 支持哪些 MCP 客户端？

A: AutoGo MCP 服务实现了标准的 MCP 协议（版本 2024-11-05），可以与任何支持 MCP 协议的客户端集成，包括：
- Claude Desktop
- Cursor IDE
- 自定义 MCP 客户端

### Q3: 如何查看所有可用的工具？

A: 使用 `tools/list` 方法可以获取所有可用工具的列表：

```bash
curl -X POST http://localhost/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_token" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/list",
    "params": {}
  }'
```

### Q4: 节点ID如何获取？

A: 使用 `autogo.node.list` 工具可以获取所有可用节点的列表，每个节点都有一个唯一的 `node_id`。

### Q5: 指令执行是同步还是异步的？

A: 指令执行是异步的。调用 `autogo.instruction.execute` 会立即返回，然后您需要使用 `autogo.instruction.getResult` 查询执行结果。

### Q6: 如何调试 MCP 请求？

A: 您可以：
1. 查看 AutoGo 服务的日志输出
2. 使用健康检查端点验证服务状态
3. 检查 HTTP 响应状态码和错误消息

### Q7: 支持批量操作吗？

A: 是的，`autogo.instruction.execute` 工具支持一次执行多个指令。将多个指令放在 `instructions` 数组中即可。

### Q8: 如何配置 MCP 服务端口？

A: 在 `manifest/config/config.yaml` 中修改 `server.address` 配置：

```yaml
server:
  address: ":8080"  # 修改为您想要的端口
```

### Q9: 如何控制节点的日志输出？

A: 使用 `autogo.log.enable` 工具可以动态控制节点的日志输出。设置 `enable: true` 开启日志输出，设置 `enable: false` 关闭日志输出。关闭日志输出可以减少网络流量，提高系统性能。节点必须在线才能控制日志输出。

## 更多资源

- [MCP 协议规范](https://modelcontextprotocol.io/)
- [JSON-RPC 2.0 规范](https://www.jsonrpc.org/specification)
- [Chrome DevTools Protocol](https://chromedevtools.github.io/devtools-protocol/)

## 技术支持

如有问题或建议，请提交 Issue 或联系开发团队。
