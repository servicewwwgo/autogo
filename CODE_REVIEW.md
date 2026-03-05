# AutoGo 代码审查报告

## 一、项目概览

- **技术栈**：Go 1.24 + GoFrame v2 + gorilla/websocket
- **职责**：节点服务（Node 服务），提供 HTTP API 与 WebSocket 服务，管理浏览器节点、下发指令/CDP/HTTP 请求、收集结果，并对外暴露 MCP（Model Context Protocol）协议接口
- **结构**：cmd 启动 → service 单例管理器 → controller / logic / manager 分层；WebSocket 处理节点连接与消息；MCP 层实现 JSON-RPC 2.0 与工具注册

---

## 二、优点

### 1. 架构清晰

- **分层明确**：`api/*` 定义请求/响应结构，`internal/controller` 处理 HTTP，`internal/logic` 实现业务，`internal/manager` 管理节点与结果状态，`internal/websocket` 独立处理长连接，职责边界清楚。
- **服务单例**：`internal/service/manager.go` 统一初始化 NodeManager、各类 ResultManager、WebSocketServer，通过 `Get*()` 对外暴露，便于测试与替换。
- **MCP 抽象**：`internal/mcp` 提供 Server、ToolRegistry、JSON-RPC 路由与工具注册机制，与业务 controller 解耦，便于扩展新工具。

### 2. 文档与注释

- 包与关键函数均配有「业务逻辑、实现方式、注意事项、相关代码」类注释，对维护和交接友好。
- `internal/consts` 集中管理消息类型、路径、Context Key，命名与注释一致。
- 已有 `docs/resource-leak-analysis.md` 对资源泄漏与未释放风险做专项分析，并给出修复优先级。

### 3. 错误与边界处理

- **WebSocket**：readPump/writePump 使用 defer 做注销与 conn 关闭；`closeOnce` 保证 `Client.close` 只执行一次，避免重复关闭 panic；节点断开后有 5 分钟延迟清理并支持重连取消。
- **节点与会话**：NodeManager 通过 `sessionID:nodeID` / `sessionID:nodeName` 区分多会话，TTL 与 nameToID 在 RemoveNode 时对「节点已过期」做了 nameToID 清理（`removeNameToIDByNodeKey`）。
- **认证**：`auth.ValidateToken` 从配置读取 `jwt.node_tokens`，日志仅打 token 前缀，避免泄露；JWT 中间件保护除 hello 外的 API。

### 4. 资源与优雅退出

- **cmd 退出路径**：`s.Run()` 返回后依次调用各 ResultManager 的 `Cleanup` 和 `WebSocketServer.Cleanup`，避免 goroutine/通道/连接长期占用。
- **ResultManager**：Instruction/CDP/HTTP 结果管理器均实现 `Cleanup(ctx)`，关闭 waiter 通道并清空缓存，支持优雅关闭。

### 5. 类型与一致性

- API 与 entity 定义清晰，请求/响应与 WebSocket 消息结构分层在 `api/*` 与 `internal/model/entity`，便于前后端与 MCP 对接。
- 常量、Context Key 使用类型化 key（如 `ctxKey`），减少字符串 key 冲突。

---

## 三、问题与建议

### 1. 资源与泄漏（参考 docs/resource-leak-analysis.md）

| 项 | 状态 | 说明 |
|----|------|------|
| pendingCleanups 延迟清理 | 已修复 | `unregisterClient` 中已起 goroutine，5 分钟后从 `pendingCleanups` 删除并受重连取消 |
| nameToID 陈旧条目 | 已修复 | `RemoveNode` 在节点已过期时调用 `removeNameToIDByNodeKey` 清理 |
| 关闭时 Cleanup | 已修复 | cmd 退出路径已调用各 Manager.Cleanup 与 wsServer.Cleanup |
| CDP/HTTP AddResult default 分支 | 建议 | 向 waiter 发送失败时也可考虑 delete waiter，缩短 waiters 占用时间（见文档 P2） |
| gcache/日志规模 | 建议 | 对缓存与 LogResultManager 做容量/条数上限与监控，防止极端流量 OOM |

### 2. 安全与配置

- **CheckOrigin**：`internal/websocket/server.go` 中 `upgrader.CheckOrigin` 固定返回 `true`，生产环境建议按来源做校验。
- **Token 配置**：生产环境必须在 `manifest/config/config.yaml` 的 `jwt.node_tokens` 中配置有效 token，且避免将带真实 token 的配置提交仓库；可结合环境变量或 CI 注入。

### 3. 可维护性

- **魔术数字**：部分超时、容量（如 60 秒读超时、54 秒 Ping、256 的 sendChan、5 分钟 TTL）可抽成 const 或配置项，便于调优与文档化。
- **MCP 与 HTTP 路由**：MCP 与现有 HTTP API 的职责划分在文档（如 mcp.md）中已有说明，建议在 README 或架构图中明确「何时走 MCP、何时走 REST」，便于新成员理解。

### 4. 测试与健壮性

- 当前未见单测目录；建议为核心路径（如 NodeManager 的 Add/Remove/GetNode、ResultManager 的 AddResult/WaitResult/Cleanup、MCP Server 的 HandleRequest）补充单元测试，对边界条件（空列表、过期、并发）做覆盖。
- 可考虑对 WebSocket 握手、登录、心跳、结果回写做集成测试或脚本化冒烟测试。

### 5. 其他细节

- **NodeManager.nodeDefaultTTL**：注释中写「30 分钟」与常量 10 分钟不一致，建议统一注释与常量值。
- **InstructionResultManager.defaultTTL**：注释写「15 分钟」而代码为 5 分钟，建议统一。

---

## 四、小结

- 整体架构清晰，分层与单例管理合理，注释与资源泄漏分析文档到位，错误处理与优雅退出考虑较全，认证与日志安全有基本保障。
- 建议优先：统一 TTL/超时等注释与常量、生产环境配置 CheckOrigin 与 token、为 Manager 与 MCP 补充单测；其余按 resource-leak-analysis 中的 P2 与缓存规模做配置与监控即可。

---

## 五、安全与配置摘要

- **认证**：API（除 hello）依赖 JWT 中间件，Token 来自 `jwt.node_tokens`；WebSocket 在 login 阶段调用 `auth.ValidateToken`。
- **敏感信息**：不在代码中写死 token；日志仅输出 token 前缀。
- **建议**：生产环境启用 CheckOrigin、限制 CORS、定期轮换 token，并对高敏感操作做审计日志。

---

*审查基于当前代码库静态阅读及 docs/resource-leak-analysis.md，未运行完整自动化测试或压测。*
