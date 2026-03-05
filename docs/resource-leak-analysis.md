# AutoGo 项目资源泄漏与未释放风险分析

随着 Web 请求增多，以下资源存在未释放或无限增长的风险，可能导致服务不可用或 OOM。

---

## 1. WebSocket：`pendingCleanups` 无限增长（高）

**位置**：`internal/websocket/server.go`

**现象**：节点断开时 `unregisterClient` 会向 `pendingCleanups` 插入 `nodeID -> cancelChan`，但**没有任何 goroutine** 在延迟（如 5 分钟）后清理这些条目。注释中的「5分钟延迟清理」未实现。

**后果**：
- 节点断开且不再重连时，对应条目永远留在 `pendingCleanups`
- 请求/节点越多，断开过的节点越多，`pendingCleanups` 持续增长
- 每个条目至少包含：一个 string key、一个 `chan struct{}`
- 长期运行或大量短连节点会导致 map 与 channel 数量无限增长，存在内存泄漏风险

**建议**：
- **方案 A**：实现延迟清理：在 `unregisterClient` 里对每个断开节点起一个 goroutine，`time.AfterFunc(5*time.Minute, ...)` 后从 `pendingCleanups` 中删除该 nodeID（删除前需用 `mu` 保护，并检查是否已被重连取消）。
- **方案 B**：若不需要“断开后 5 分钟内重连可恢复”的语义，则不要在断开时往 `pendingCleanups` 里塞条目，或仅在真正有延迟清理逻辑时再写入。

---

## 2. NodeManager：`nameToID` 陈旧条目不清理（中）

**位置**：`internal/manager/node_manager.go`

**现象**：节点数据在 `nodes`（gcache）里带 TTL（如 10 分钟），过期后 gcache 会自动删掉；但 **nameToID 不会随之更新**。只有在显式调用 `RemoveNode` 时才会根据节点信息从 nameToID 里删除对应 nameKey。

若节点因长时间未心跳被 gcache TTL 过期掉，之后才断开连接，此时：
- `RemoveNode` 被调用时，`nodes.Remove(ctx, nodeKey)` 已取不到该节点（已被 TTL 清理）
- `nodeEntity` 为 nil，无法拿到 `NodeName`，**不会执行 `nm.nameToID.Remove(nameKey)`**
- 导致 nameToID 中长期保留“已过期节点”的 name -> nodeKey 映射

**后果**：nameToID 只增不减（对已过期且后来断开的节点），映射表持续增大，存在内存与逻辑上的泄漏。

**建议**：
- 在 `RemoveNode` 中，若从 `nodes` 拿不到节点，仍根据 `nodeID` 和当前 sessionID 尝试清理 nameToID：例如用 `nameToID` 做一次“按 value 等于 nodeKey 的条目”的扫描并删除，或维护 nodeID -> name 的反向映射便于在无 node 实体时也能删除 nameToID 条目。
- 或：为 nameToID 的条目也设 TTL/过期机制，与 nodes 的 TTL 一致，避免长期堆积。

---

## 3. 结果管理器：`waiters` 在“通道满”分支未删除（低～中）

**位置**：`internal/manager/cdp_result_manager.go`、`internal/manager/http_result_manager.go`

**现象**：`AddResult` 中若向 waiter 通道发送失败（`default` 分支），注释写“不删除等待通道，让等待者超时后自己清理”。超时分支里会 `delete(crm/hrm.waiters, id)`，因此同一 id 的 waiter 最终会被删掉，但会多占用到超时时间（如 5 分钟）。

**后果**：高并发、大量超时或慢响应时，waiters 中条目数量与存活时间都会增加，短时间内存与 map 体积会上去；若超时时间较长，会放大影响。

**建议**：在 `default` 分支里也 `delete(crm/hrm.waiters, id)`，避免同一 id 的 waiter 长期留在 map 中；等待方超时后只需安全忽略“通道可能已从 map 移除”的情况。

---

## 4. 关闭时未统一清理（中，影响优雅退出）

**位置**：`internal/cmd/cmd.go`、各 Manager

**现象**：`CDPResultManager`、`HttpResultManager`、`InstructionResultManager` 均实现了 `Cleanup(ctx)`，用于关闭所有 waiter 通道并清空缓存，但 **cmd 的 Main 中 `s.Run()` 退出后没有调用任何管理器的 Cleanup**。WebSocket 层也没有在关闭时清理 `clients` / `pendingCleanups`。

**后果**：进程退出时若依赖 os.Exit 或强制杀进程则影响有限；若要做优雅关闭（先停接受新请求、再排空进行中的请求），不调用 Cleanup 会导致：
- 仍在等待结果的 goroutine 无法被唤醒或会阻塞更久
- 资源释放依赖进程退出，不利于平滑重启和资源回收

**建议**：在 HTTP/WebSocket 服务器关闭路径上（如监听 `ctx.Done()` 或 `signal.Notify`）依次调用各 result manager 的 `Cleanup`，并对 WebSocket 的 `clients`、`pendingCleanups` 做关闭与清空（先关闭所有 client 连接，再清 map）。

---

## 5. 缓存与日志规模（需关注配置）

**位置**：`NodeManager`（gcache）、各 ResultManager（gcache）、`LogResultManager`（每节点最多 10000 条）

**现象**：gcache 默认通常不限制条目数，仅靠 TTL 回收；节点/会话多时，nodes、results、logs 的条目数会随请求和连接数增长。

**后果**：在大量节点、大量并发指令/CDP/HTTP 请求下，内存可能持续增长，需结合监控和限流。

**建议**：为 gcache 设置合理 `MaxSize`（若框架支持），或为“结果缓存”做按 id 的批量过期；LogResultManager 已有每节点 10000 条上限，可再评估按节点数或总内存做上限。

---

## 6. 其他检查结论（当前未见明显泄漏）

- **WebSocket readPump/writePump**：退出时通过 `defer` 调用 `unregisterClient` 和 `conn.Close()`，`writePump` 中 `ticker.Stop()` 和 `conn.Close()` 在 defer 中执行，连接和定时器会释放。
- **Instruction result waiter**：超时分支中会 `close(waiter)` 并 `delete(irm.waiters, instructionID)`，且 instruction 的 `default` 分支会 `delete(irm.waiters, instructionID)`，设计上会清理。
- **Context**：`context.WithTimeout` / `WithCancel` 在对应分支都有 `defer cancel()`，未发现明显 context 泄漏。

---

## 修复优先级建议

| 优先级 | 项 | 说明 |
|--------|----|------|
| P0 | pendingCleanups 无限增长 | 实现延迟清理或不再写入，避免 map/channel 无限增长 |
| P1 | nameToID 陈旧条目 | RemoveNode 在节点已过期时仍清理 nameToID |
| P1 | 关闭时 Cleanup | 在服务器关闭路径调用各 Manager.Cleanup 与 WS 清理 |
| P2 | CDP/HTTP AddResult default 分支 | 发送失败时也 delete waiter，缩短 waiters 占用时间 |
| P2 | gcache/日志规模 | 配置上限与监控，防止极端流量下 OOM |

以上修改可显著降低长时间运行、高请求量下的资源未释放与不可用风险。
