# AutoGo：基于 MCP 的浏览器节点服务

---

## 摘要

**AutoGo** 是一个使用 Go 语言实现的**浏览器节点服务**，为远程浏览器实例提供统一的 HTTP API 与 WebSocket 通信能力，并对外暴露 **Model Context Protocol (MCP)** 接口。服务负责管理浏览器节点的注册与心跳、接收并转发指令（Instruction）、Chrome DevTools Protocol (CDP) 命令与 HTTP 请求至对应节点，并通过异步结果管理器收集执行结果与日志。本文档以技术论文形式描述系统架构、核心模块、通信协议及配置方式。

**关键词**：浏览器自动化；MCP；WebSocket；Chrome DevTools Protocol；节点管理；指令执行；异步结果收集

---

## 1. 引言

### 1.1 背景与动机

在分布式浏览器自动化场景中，需要有一层**节点服务**：接受来自编排端（如 AutoPy、Auto 等）的请求，将指令、CDP 命令或 HTTP 请求下发到具体的浏览器节点（通常为安装了扩展或受控的 Chrome 实例），并统一收集执行结果与日志。AutoGo 旨在提供这一中间层：以单一进程同时提供 HTTP API 与 WebSocket 长连接，支持多节点、多会话的注册与隔离，并兼容 MCP 协议以便与支持 MCP 的客户端（如 Cursor IDE、Claude Desktop）直接集成。

### 1.2 目标与范围

- **主要目标**：在给定配置（如 `config.yaml` 中的 `jwt.node_tokens`、服务端口）下，启动 HTTP 与 WebSocket 服务；接受浏览器节点的 WebSocket 连接与登录；接受来自客户端的节点管理、指令执行、CDP 执行、HTTP 执行及日志查询请求；通过 MCP 协议暴露上述能力为标准化工具。
- **范围**：涵盖服务启动与路由（cmd）、全局服务与管理器（service、manager）、WebSocket 连接与消息处理（websocket）、MCP 服务器与工具注册（mcp）、认证（auth）、以及各业务逻辑与控制器（logic、controller）。不包含浏览器端扩展或 CDP 执行的具体实现（由节点端完成）。

### 1.3 文档结构

第二节给出系统总体架构与依赖关系；第三节介绍核心模块（节点管理、WebSocket、结果管理器、MCP）；第四节描述通信协议与消息类型；第五节说明配置与运行方式；第六节总结并给出相关文档索引。

---

## 2. 系统架构

### 2.1 总体架构

AutoGo 采用「单进程 HTTP + WebSocket + MCP」的集中式节点服务架构：

```
                    +------------------+
                    |  MCP 客户端      |
                    | (Cursor / 其他)  |
                    +--------+---------+
                             | HTTP JSON-RPC
                             v
+------------------+   +-----+-----+   +------------------------+
|  AutoGo 进程     |   |  MCP     |   |  HTTP API (REST)       |
|  main → cmd     |   |  Server  |   |  node / instruction    |
|  InitManagers   |   |  /mcp    |   |  cdp / http / log      |
+--------+--------+   +-----+-----+   +------------+-----------+
         |                     |                    |
         v                     v                    v
+------------------+   +--------------------------------------------------+
|  WebSocket       |   |  Manager 层                                      |
|  Server (/ws)   |   |  NodeManager / InstructionResultManager          |
|  readPump       |   |  CDPResultManager / HttpResultManager            |
|  writePump      |   |  LogResultManager                                |
+--------+--------+   +--------------------------------------------------+
         |                     ^
         | 长连接 + 消息路由     | 结果写入 / 等待
         v                     |
+------------------+   +--------------------------------------------------+
|  浏览器节点      |   |  Logic 层 → Controller 层 → HTTP/MCP 入口        |
|  (Chrome+扩展)  |   |  instruction / cdp / http / log / node           |
+------------------+   +--------------------------------------------------+
```

- **入口**：`main.go` 调用 `cmd.Main.Run`，在 `Func` 中依次执行 `InitManagers()`、注册 WebSocket 与 HTTP 路由、`s.Run()`；退出时执行各 Manager 与 WebSocket 的 `Cleanup`。
- **HTTP**：除 `/api/hello` 外，其余 API 经 JWT 中间件认证；路由按模块绑定（node、instruction、cdp、http、log），另有 `/api/http/{node_id}/*` 的 HTTP 代理。
- **MCP**：`POST /mcp` 接收 JSON-RPC 2.0 请求，支持 `initialize`、`tools/list`、`tools/call`；工具实现委托给 logic 层，与 REST 共用同一套 Manager 与 WebSocket。
- **WebSocket**：路径 `/ws`，节点连接后发送 `login` 消息完成 Token 校验与注册；之后可接收指令/CDP/HTTP 消息并回写结果与日志；服务器通过 NodeManager 维护节点状态，通过各 ResultManager 存储结果供 HTTP/MCP 轮询或等待。

### 2.2 技术栈与依赖

- **语言与运行时**：Go 1.24。
- **主要依赖**：GoFrame v2（HTTP、配置、日志、缓存、并发原语）、gorilla/websocket、google/uuid。
- **通信**：HTTP/JSON（REST + JSON-RPC 2.0）；WebSocket 文本帧 JSON 消息。
- **认证**：基于配置的 Token 白名单（`jwt.node_tokens`），支持 Authorization Bearer、X-Auth-Token、Token 三种 Header；WebSocket 在 login 阶段校验同一配置。

---

## 3. 核心模块

### 3.1 服务与管理器初始化（service / manager）

**service** 包通过包级变量持有全局单例：NodeManager、InstructionResultManager、CDPResultManager、HttpResultManager、LogResultManager、WebSocketServer。`InitManagers()` 按顺序构造上述实例，并将前五个注入 WebSocketServer；此后各 logic 通过 `service.Get*()` 获取对应实例。

**NodeManager**（`internal/manager/node_manager.go`）负责节点生命周期与查询：

- 存储结构：`nodes`（gcache，key 为 `sessionID:nodeID`，TTL 默认 10 分钟）、`nameToID`（gmap，key 为 `sessionID:nodeName`，value 为 `sessionID:nodeID`）；读写由 `rwmu` 保护。
- 行为：`AddNode` 在登录成功后写入节点并刷新 TTL；`RemoveNode` 在连接断开时移除节点并清理 nameToID（含节点已因 TTL 过期时通过 `removeNameToIDByNodeKey` 扫描清理）；`UpdateNodeTTL` 在心跳时刷新 TTL；`GetNode` / `GetNodeByName` / `GetAllNodeByPage` 提供按 ID、按名称及分页查询。
- 多会话：所有 key 均带 `sessionID`（来自 `auth.ValidateToken` 返回的会话 ID），实现同一物理节点在不同 token/会话下的逻辑隔离。

**结果管理器**（InstructionResultManager、CDPResultManager、HttpResultManager）模式一致：

- 使用 gcache 存结果（按 instructionId/cdpId/httpId），并维护 `waiters map[string]chan *Result` 供调用方阻塞等待；超时或收到结果后关闭 channel 并删除 waiter；支持 `Cleanup(ctx)` 在服务关闭时统一关闭所有 waiter 并清空缓存。
- Instruction 以「批量结果」为单位写入；CDP/HTTP 以单条结果为单位，通过 `AddResult` 写入并可选唤醒 `WaitResult`。
- LogResultManager 按 nodeID 存储日志条目（如每节点上限 10000 条），供日志列表与 MCP 工具使用。

### 3.2 WebSocket 服务器（websocket）

**WebSocketServer** 持有各 Manager 引用、`upgrader`、`clients map[string]*Client`、`pendingCleanups map[string]chan struct{}` 及读写锁 `mu`。

- **连接建立**：HTTP 升级为 WebSocket 后创建 `Client`（含 `conn`、`sendChan`、`ctx/cancel`），启动 `readPump` 与 `writePump`；此时尚未有 nodeID。
- **登录**：客户端发送 `type: "login"` 的消息，携带 nodeToken、nodeID、nodeName、nodeType；服务端调用 `auth.ValidateToken`，通过则把 sessionID 写入 context 与 client.ctx，调用 `nodeManager.AddNode` 与 `registerClient`（设置 client.nodeID 并写入 clients）；若该 nodeID 已有连接则先关闭旧连接；若有 pendingCleanup 则关闭其 channel 取消延迟清理。
- **心跳**：`type: "heartbeat"` 时调用 `nodeManager.UpdateNodeTTL` 并回写心跳响应；readPump 侧设置 60 秒读超时与 Pong 处理器以保活。
- **结果与日志**：`instructions` / `cdp` / `http` 类型消息解析后写入对应 ResultManager；`log` 类型写入 LogResultManager；`logger` 类型仅记录状态。
- **断开**：readPump 退出时 defer 中调用 `unregisterClient`（若 nodeID 非空），关闭连接；`unregisterClient` 中从 clients 删除、调用 nodeManager.RemoveNode、向 pendingCleanups 写入取消 channel，并启动 5 分钟后从 pendingCleanups 删除该 nodeID 的 goroutine（若期间重连则通过 close(cancelChan) 取消）。
- **发送**：`SendToNode` 根据 nodeID 找到 Client，将消息序列化后非阻塞写入 `sendChan`；`writePump` 从 sendChan 取数据写出，并每 54 秒发 Ping；通道满时返回错误由调用方处理。
- **优雅关闭**：`Cleanup(ctx)` 先复制并清空 clients 与 pendingCleanups，再对复制出的 Client 逐一 `close`，避免 readPump 的 defer 中重复操作。

### 3.3 MCP 服务器（mcp）

**Server** 持有 `ToolRegistry`、版本与名称；`HandleRequest` 根据 JSON-RPC 的 `method` 分发到 `initialize`、`tools/list`、`tools/call`。

- **initialize**：返回协议版本 `2024-11-05`、capabilities（tools.listChanged: false）、serverInfo。
- **tools/list**：从 registry 列出所有已注册 Tool（name、description、inputSchema）。
- **tools/call**：解析 `params.name` 与 `params.arguments`，从 registry 取对应 Tool 的 Handler，注入 context（含 sessionID，若来自认证）后执行，将结果封装为 MCP 规定的 content 格式返回；错误以 JSON-RPC error 返回（如 -32000 工具执行失败）。

**ToolRegistry** 为全局单例，`AutoRegisterTools` 中注册节点管理（如 autogo.node.list、autogo.node.getByName）、指令执行与结果查询（autogo.instruction.execute、autogo.instruction.getResult）、CDP（autogo.cdp.execute）、HTTP（autogo.http.execute）、日志（autogo.log.list、autogo.log.enable）等工具；各工具 Handler 内部调用现有 logic，与 REST API 共用同一套 Manager 与 WebSocket。

### 3.4 认证（auth）

**ValidateToken(ctx, token)** 从配置 `jwt.node_tokens`（map[string]string，key 为 token，value 为 sessionID）中查找 token；存在则返回对应 sessionID 与 true，否则返回空与 false。配置为空或未配置时拒绝所有请求。日志中仅输出 token 前缀，避免泄露。HTTP 侧由 `middleware.JwtAuth` 在请求链中调用校验；WebSocket 在 handleLoginMessage 中调用，通过后将 sessionID 写入 context 并用于 NodeManager 与后续逻辑。

---

## 4. 通信协议与消息类型

### 4.1 WebSocket 消息类型（consts）

| 类型常量           | 值            | 方向       | 说明                     |
|--------------------|---------------|------------|--------------------------|
| MsgTypeLogin       | "login"       | 客户端→服务端 | 携带 nodeToken、nodeID、nodeName、nodeType；服务端校验后注册节点并回复成功/失败 |
| MsgTypeHeartbeat   | "heartbeat"   | 双向       | 保活；服务端更新 TTL 并回复 |
| MsgTypeInstructions| "instructions"| 双向       | 指令下发与结果回写       |
| MsgTypeCDP         | "cdp"         | 双向       | CDP 命令与结果           |
| MsgTypeHTTP        | "http"        | 双向       | HTTP 请求与结果          |
| MsgTypeLog         | "log"         | 客户端→服务端 | 节点日志上报             |
| MsgTypeLogger      | "logger"      | 客户端→服务端 | Logger 开关状态          |
| MsgTypeError       | "error"       | 客户端→服务端 | 节点错误上报             |

消息体为 JSON，根级别包含 `type` 与 `data`；具体结构见 `internal/model/entity/websocket.go`。

### 4.2 HTTP API 与 MCP 端点

- **REST**：`/api/node/*`（节点列表、按名称查询）、`/api/instruction`（执行、取结果）、`/api/cdp`、`/api/http`、`/api/http/{node_id}/*`（代理）、`/api/log/*`；除 hello 外需在 Header 中携带有效 token。
- **MCP**：`POST /mcp` 为 JSON-RPC 2.0 端点；`GET /mcp/health` 为健康检查；MCP 调用同样需在 Header 中携带 token，以便在 context 中注入 sessionID（若实现中从 token 解析 sessionID）。
- 详细 MCP 工具列表、参数及示例见项目内 `mcp.md`。

**HTTP 标准响应格式**：所有经 `MiddlewareHandlerResponse` 的 API 返回统一 JSON 结构 `{ "code": number, "message": string, "data": any }`。成功时 `code === 0`，`data` 为业务载荷。例如节点按名称查询 `GET /api/node/detail-by-name?node_name=xxx` 成功时 `data` 为 `{ "list": [{ "node_id", "node_name", "node_type", "node_token" }, ...], "total": number }`，客户端可取 `data.list[0].node_id` 作为节点 ID。

**HTTP 代理与 Bit Browser**：`/api/http/{node_id}/*` 将请求转发到对应节点，由节点侧执行实际 HTTP 调用。编排端（如 Auto）可经此代理访问节点本地的 Bit Browser 等接口，例如 `POST /api/http/{node_id}/browser/open`、`/browser/close`，路径与 body 由节点或节点上的本地服务（如 Bit Browser 本地 API）处理；`browser_seq`（浏览器序号）等参数由编排端与节点约定在 body 或路径中传递。

---

## 5. 配置与运行

### 5.1 配置文件

主配置位于 `manifest/config/config.yaml`（可由 GoFrame 配置机制覆盖）：

- **server.address**：HTTP 监听地址，如 `:80`。
- **jwt.node_tokens**：`map[string]string`，key 为节点 token，value 为会话 ID；用于 HTTP 与 WebSocket 认证；生产环境必须配置且不得提交真实 token 到仓库。
- **logger**：日志级别、输出、路径等。
- **http.proxy_host**：可选，本地代理地址。

### 5.2 启动与关闭

- 启动：执行 `main` 命令（如 `go run .` 或编译后运行），依次完成 InitManagers、绑定 `/ws` 与 HTTP 路由、`s.Run()`。
- 关闭：HTTP 服务器在收到关闭信号后退出 `s.Run()`，随后执行各 ResultManager 的 `Cleanup` 与 `WebSocketServer.Cleanup`，释放 waiter、缓存与所有 WebSocket 连接。

### 5.3 构建与部署

- 项目提供 `build-ubuntu.ps1`、`build-centos10.ps1` 等脚本用于生成 Linux 二进制；部署方式可参考仓库内与节点扩展（如 AutoJS）的配套文档；Docker 与编排方式见运维文档。

---

## 6. 总结与相关文档

AutoGo 以单一进程提供浏览器节点的注册、指令/CDP/HTTP 执行与结果收集，并通过 MCP 暴露标准化工具接口，便于与 AI 助手或自动化编排系统集成。核心设计包括：基于 Token 的多会话节点管理、WebSocket 长连接与消息类型路由、异步结果管理器与统一 Cleanup、以及 MCP 与 REST 共用业务逻辑的架构。

- **代码审查与资源**：见 `CODE_REVIEW.md`；资源泄漏与修复优先级见 `docs/resource-leak-analysis.md`。
- **MCP 使用说明**：见 `mcp.md`（协议、认证、工具列表、示例与常见问题）。
- **与节点端配合**：浏览器节点需实现 WebSocket 连接、login/heartbeat/instructions/cdp/http/log 等消息的收发与本地执行，与本文描述的服务端协议一致即可对接。

---

*文档版本与代码库一致，如有变更以仓库为准。*
