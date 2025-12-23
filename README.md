# Node Service

一个基于 GoFrame 框架的浏览器节点管理服务，提供 WebSocket 连接和 HTTP API 接口，用于管理浏览器节点、标签页、指令执行和 CDP（Chrome DevTools Protocol）命令。

## 📋 目录

- [功能特性](#功能特性)
- [技术栈](#技术栈)
- [快速开始](#快速开始)
- [配置说明](#配置说明)
- [API 文档](#api-文档)
- [WebSocket 协议](#websocket-协议)
- [JavaScript 客户端](#javascript-客户端)
- [开发指南](#开发指南)
- [项目结构](#项目结构)
- [许可证](#许可证)

## ✨ 功能特性

- 🌐 **节点管理**: 支持多个浏览器节点通过 WebSocket 连接，实时管理节点状态
- 📑 **标签页管理**: 管理每个节点下的浏览器标签页，支持标签页的创建、删除和查询
- 🎯 **指令执行**: 支持在指定标签页上执行指令列表，支持延迟、重试、超时等参数，自动等待执行结果（最多30秒），支持异步获取未完成的指令结果
- 🔧 **CDP 命令**: 支持执行 Chrome DevTools Protocol 命令，直接与浏览器进行底层交互
- 🔄 **实时通信**: 基于 WebSocket 的双向通信，支持心跳保活
- 📊 **结果管理**: 异步执行结果管理，支持超时等待和结果查询
- 📝 **详细日志**: 完整的日志记录系统，便于调试和监控
- 🚀 **高性能**: 使用读写锁保证并发安全，支持高并发访问

## 🛠 技术栈

- **框架**: [GoFrame v2](https://goframe.org/) - 模块化、高性能的 Go 应用开发框架
- **WebSocket**: [Gorilla WebSocket](https://github.com/gorilla/websocket) - Go 语言的 WebSocket 实现
- **语言**: Go 1.18+
- **架构**: 分层架构（Controller -> Logic -> Manager -> Entity）

## 🚀 快速开始

### 环境要求

- Go 1.18 或更高版本
- 可选：MySQL（如果使用数据库功能）

### 安装

```bash
# 克隆项目
git clone <repository-url>
cd node

# 安装依赖
go mod download
```

### 运行

```bash
# 直接运行
go run .

# 或使用 Makefile
make run
```

### 构建

```bash
# 构建可执行文件
go build -o bin/node.exe .

# 或使用 Makefile
make build
```

### 访问

- **HTTP API**: http://localhost:8000
- **Swagger 文档**: http://localhost:8000/swagger
- **WebSocket**: ws://localhost:8000/ws

## ⚙️ 配置说明

### 配置文件位置

配置文件位于 `manifest/config/config.yaml`

### 主要配置项

```yaml
# 服务器配置
server:
  address:     ":8000"        # 服务器监听地址
  openapiPath: "/api.json"    # OpenAPI 文档路径
  swaggerPath: "/swagger"     # Swagger UI 路径
  errorStack:  true           # 显示错误堆栈
  errorLog:    true           # 记录错误日志
  accessLog:   true           # 记录访问日志

# 日志配置
logger:
  level: "all"                # 日志级别: all, dev, prod, none
  stdout: true                # 输出到控制台
  path: "logs"                # 日志文件目录
  file: "{Y-m-d}.log"         # 日志文件名格式
  format: "{datetime} {level} {content}"  # 日志格式

# 数据库配置（可选）
database:
  default:
    link: "mysql:root:12345678@tcp(127.0.0.1:3306)/test"
    debug: false              # 是否显示 SQL 日志
```

### 环境变量

可以通过环境变量覆盖配置：

```bash
# Windows PowerShell
$env:GF_GCFG_FILE="manifest/config/config.yaml"
$env:GF_GLOG_LEVEL="all"

# Linux/Mac
export GF_GCFG_FILE=manifest/config/config.yaml
export GF_GLOG_LEVEL=all
```

## 📚 API 文档

### 节点管理 API

#### 获取节点列表

```http
GET /api/node/list
```

**响应示例**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "node_type": "chrome",
        "node_id": "node-001",
        "node_name": "Chrome Node 1",
        "node_token": "token-123456"
      }
    ]
  }
}
```

### 标签页管理 API

#### 获取标签页列表

```http
GET /api/tab/list/{node_id}
```

**路径参数**:
- `node_id` (string, required): 节点ID

**响应示例**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "tabId": 1,
        "tabIndex": 0,
        "url": "https://example.com"
      }
    ]
  }
}
```

### 指令执行 API

#### 执行指令

```http
POST /api/instruction/{node_id}/{tabId}
```

**路径参数**:
- `node_id` (string, required): 节点ID
- `tabId` (int, required): 标签页ID

**请求体**:
```json
{
  "instructions": [
    {
      "instructionID": "inst-001",
      "tabId": 1,
      "type": "navigate",
      "delay": 0,
      "retry": 0,
      "timeout": 30000,
      "ignoreError": false,
      "created_at": 1704067200000,
      "url": "https://example.com"
    },
    {
      "instructionID": "inst-002",
      "tabId": 1,
      "type": "input",
      "delay": 500,
      "retry": 0,
      "timeout": 10000,
      "ignoreError": false,
      "created_at": 1704067201000,
      "elementName": "用户名输入框",
      "text": "testuser",
      "clear": true
    }
  ]
}
```

**支持的指令类型**:
- `navigate` - 导航到指定URL
- `executeScript` - 执行JavaScript脚本
- `findElement` - 查找页面元素
- `input` - 输入文本
- `keyboard` - 键盘操作
- `mouse` - 鼠标操作
- `getAttribute` - 获取元素属性
- `setAttribute` - 设置元素属性
- `screenshot` - 截图

详细指令类型说明请参考 [examples/instruction-examples.md](examples/instruction-examples.md)

**响应说明**:
- 指令下发后，系统会自动等待所有指令的执行结果（最多等待30秒）
- 如果30秒内收到所有指令的结果，响应中会包含所有结果
- 如果30秒内未收到部分指令的结果，响应中会包含已收到的结果和未完成的指令ID列表
- 对于未完成的指令，可以通过 `GetResult` API 继续等待获取结果

**响应示例**（全部完成）:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "success": true,
    "message": "指令已成功下发，已收到 2/2 个结果",
    "results": [
      {
        "tabId": 1,
        "instructionID": "inst-001",
        "success": true,
        "error": "",
        "duration": 150,
        "data": {}
      },
      {
        "tabId": 1,
        "instructionID": "inst-002",
        "success": true,
        "error": "",
        "duration": 200,
        "data": {}
      }
    ],
    "pending_instruction_ids": []
  }
}
```

**响应示例**（部分完成）:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "success": true,
    "message": "指令已成功下发，已收到 1/2 个结果，1 个指令结果未完成，可通过GetResult API继续获取",
    "results": [
      {
        "tabId": 1,
        "instructionID": "inst-001",
        "success": true,
        "error": "",
        "duration": 150,
        "data": {}
      }
    ],
    "pending_instruction_ids": ["inst-002"]
  }
}
```

#### 获取指令执行结果

```http
GET /api/instruction/result/{instruction_id}
```

**路径参数**:
- `instruction_id` (string, required): 指令ID

**说明**:
- 用于获取指定指令的执行结果
- 如果结果已存在，立即返回
- 如果结果不存在，会等待结果返回（最多等待30秒）
- 适用于获取在执行指令API中未完成的指令结果

**响应示例**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "tabId": 1,
    "instructionID": "inst-002",
    "success": true,
    "error": "",
    "duration": 200,
    "data": {}
  }
}
```

### CDP 命令 API

#### 执行 CDP 命令

```http
POST /api/cdp/{node_id}
```

**路径参数**:
- `node_id` (string, required): 节点ID

**请求体**:
```json
{
  "type": "Page.navigate",
  "id": "cmd-001",
  "data": {
    "url": "https://example.com"
  }
}
```

**响应示例**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "type": "Page.navigate",
    "id": "cmd-001",
    "success": true,
    "data": {}
  }
}
```

### 使用 Swagger UI

启动服务后，访问 http://localhost:8000/swagger 查看完整的 API 文档和在线测试功能。

## 🔌 WebSocket 协议

### 连接地址

```
ws://localhost:8000/ws
```

### JavaScript 客户端

我们提供了完整的 JavaScript WebSocket 客户端示例，位于 `examples/` 目录。

#### 快速使用

**在浏览器中**:

```html
<script src="examples/websocket-client.js"></script>
<script>
const client = new NodeWebSocketClient('ws://localhost:8000/ws', {
    node_type: 'chrome',
    node_id: 'node-001',
    node_name: 'Chrome Node 1',
    node_token: 'token-123456'
});

client.connect();

client.onLoginSuccess = (data) => {
    console.log('登录成功:', data);
};

client.onInstructions = (data) => {
    // 执行指令并返回结果
    const results = data.instructions.map(inst => ({
        tabId: inst.tabId,
        instructionID: inst.instructionID,
        success: true,
        duration: 100,
        data: {}
    }));
    client.sendInstructionResults(data.tabId, results);
};
</script>
```

**在 Node.js 中**:

```javascript
const WebSocket = require('ws');
const NodeWebSocketClient = require('./examples/websocket-client.js');

const client = new NodeWebSocketClient('ws://localhost:8000/ws', {
    node_type: 'chrome',
    node_id: 'node-001',
    node_name: 'Chrome Node 1',
    node_token: 'token-123456'
});

client.connect();
```

#### 完整示例

查看 `examples/websocket-example.html` 获取完整的 HTML 示例页面，或查看 `examples/README.md` 获取详细的 API 文档。

### 消息格式

所有消息采用 JSON 格式：

```json
{
  "type": "消息类型",
  "data": {}
}
```

### 消息类型

#### 1. 登录消息 (login)

**客户端 -> 服务器**:
```json
{
  "type": "login",
  "data": {
    "node_type": "chrome",
    "node_id": "node-001",
    "node_name": "Chrome Node 1",
    "node_token": "token-123456"
  }
}
```

**服务器 -> 客户端**:
```json
{
  "type": "login",
  "data": {
    "success": true,
    "message": "login success!",
    "error": "",
    "node_id": "node-001"
  }
}
```

#### 2. 心跳消息 (heartbeat)

**客户端 -> 服务器**:
```json
{
  "type": "heartbeat",
  "data": {
    "timestamp": 1704067200000
  }
}
```

**服务器 -> 客户端**:
```json
{
  "type": "heartbeat",
  "data": {
    "success": true
  }
}
```

#### 3. 标签页消息 (tabs)

**客户端 -> 服务器**:
```json
{
  "type": "tabs",
  "data": {
    "tabId": 1,
    "tabIndex": 0,
    "url": "https://example.com"
  }
}
```

#### 4. 指令执行结果消息 (instructions)

**客户端 -> 服务器**:
```json
{
  "type": "instructions",
  "data": {
    "tabId": 1,
    "results": [
      {
        "tabId": "1",
        "instructionID": "inst-001",
        "success": true,
        "error": "",
        "duration": 150,
        "data": {}
      }
    ]
  }
}
```

#### 5. CDP 命令执行结果消息 (cdp)

**客户端 -> 服务器**:
```json
{
  "type": "cdp",
  "data": {
    "type": "Page.navigate",
    "id": "cmd-001",
    "success": true,
    "data": {}
  }
}
```

#### 6. 错误消息 (error)

**客户端 -> 服务器**:
```json
{
  "type": "error",
  "data": {
    "error": "错误描述",
    "message": "错误消息",
    "code": 500
  }
}
```

### 连接流程

1. 客户端建立 WebSocket 连接
2. 客户端发送登录消息进行身份验证
3. 服务器验证并注册节点
4. 客户端定期发送心跳消息保持连接
5. 客户端发送标签页更新消息
6. 服务器通过 WebSocket 发送指令和 CDP 命令
7. 客户端执行后返回结果

## 💻 开发指南

### 项目结构

```
node/
├── api/                    # API 定义层
│   ├── node/              # 节点管理 API
│   ├── tab/               # 标签页管理 API
│   ├── instruction/       # 指令执行 API
│   └── cdp/               # CDP 命令 API
├── internal/              # 内部代码
│   ├── cmd/              # 命令行和启动逻辑
│   ├── consts/           # 常量定义
│   ├── controller/       # 控制器层
│   ├── logic/            # 业务逻辑层
│   ├── manager/          # 管理器层
│   ├── model/            # 数据模型
│   ├── service/          # 服务层
│   └── websocket/        # WebSocket 服务器
├── manifest/             # 配置文件
│   └── config/          # 配置文件
├── main.go              # 程序入口
└── go.mod               # Go 模块定义
```

### 代码分层

- **API 层** (`api/`): 定义 API 接口和请求/响应结构
- **控制器层** (`internal/controller/`): 处理 HTTP 请求，调用逻辑层
- **逻辑层** (`internal/logic/`): 实现业务逻辑，调用服务层
- **管理器层** (`internal/manager/`): 管理节点、标签页、结果等状态
- **模型层** (`internal/model/`): 定义数据实体结构
- **服务层** (`internal/service/`): 提供全局服务访问接口

### 开发环境设置

1. **安装 Go 1.18+**
2. **安装 VS Code 和 Go 扩展**（推荐）
3. **配置调试环境**（参考 `DEBUG.md`）

### 调试

项目已配置 VS Code 调试环境，按 `F5` 即可启动调试。

详细调试说明请参考 [DEBUG.md](DEBUG.md)

### 运行测试

```bash
# 运行所有测试
go test -v ./...

# 运行特定包的测试
go test -v ./internal/logic/node

# 查看测试覆盖率
go test -cover ./...
```

### 代码规范

- 使用 `goimports` 格式化代码
- 遵循 Go 官方代码规范
- 所有公共函数和类型都需要注释
- 使用有意义的变量和函数名

### 提交代码

```bash
# 格式化代码
go fmt ./...

# 检查代码
go vet ./...

# 运行测试
go test ./...
```

## 📦 部署

### Docker 部署

```bash
# 构建 Docker 镜像
docker build -t node-service:latest .

# 运行容器
docker run -d -p 8000:8000 node-service:latest
```

### 二进制部署

```bash
# 构建二进制文件
go build -o bin/node.exe .

# 运行
./bin/node.exe
```

## 🔍 监控和日志

### 日志位置

- 控制台输出: 实时显示
- 日志文件: `logs/{Y-m-d}.log`

### 日志级别

- `all`: 显示所有日志（开发环境）
- `dev`: 开发环境日志
- `prod`: 生产环境日志（只显示错误和警告）
- `none`: 不显示日志

### 日志格式

```
{datetime} {level} {content}
```

示例:
```
2024-01-01 12:00:00 INFO 节点已添加/更新: node_id=node-001, node_name=Chrome Node 1
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

[添加许可证信息]

## 📦 JavaScript 客户端示例

项目提供了完整的 JavaScript WebSocket 客户端示例，位于 `examples/` 目录：

- `websocket-client.js` - WebSocket 客户端类库
- `websocket-example.html` - 完整的 HTML 示例页面
- `examples/README.md` - 详细的客户端使用文档

### 快速开始

1. **在浏览器中使用**:
   - 打开 `examples/websocket-example.html`
   - 配置连接参数
   - 点击"连接"按钮

2. **在代码中使用**:
   ```javascript
   const client = new NodeWebSocketClient('ws://localhost:8000/ws', {
       node_type: 'chrome',
       node_id: 'node-001',
       node_name: 'Chrome Node 1',
       node_token: 'token-123456'
   });
   
   client.connect();
   ```

详细使用说明请参考 [examples/README.md](examples/README.md)

## 🔗 相关链接

- [GoFrame 文档](https://goframe.org/)
- [Gorilla WebSocket](https://github.com/gorilla/websocket)
- [Chrome DevTools Protocol](https://chromedevtools.github.io/devtools-protocol/)
- [WebSocket API (MDN)](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket)

## 📞 联系方式

[添加联系方式]

---

**注意**: 这是一个开发中的项目，API 可能会发生变化。建议在生产环境使用前进行充分测试。

