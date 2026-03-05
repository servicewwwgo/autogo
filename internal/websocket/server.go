// Package websocket 实现了WebSocket服务器功能
//
// 业务逻辑：提供浏览器节点与服务器之间的实时双向通信通道，支持节点注册、心跳保活、指令下发、
// CDP命令执行和HTTP请求执行等功能，实现分布式浏览器自动化任务的分发和结果收集。
//
// 实现方式：基于 gorilla/websocket 库实现WebSocket协议，使用读写分离的协程模型（readPump/writePump），
// 通过消息类型路由机制分发不同类型的消息，使用读写锁保证并发安全，支持节点重连和资源清理。
//
// 注意事项：
//   - 节点连接断开后会有5分钟延迟清理机制，节点重新上线可取消清理任务
//   - 发送通道容量为256，通道满时会返回错误，需要调用方处理
//   - 当前未实现节点Token验证，生产环境需要添加身份验证
//   - CheckOrigin 函数当前允许所有来源，生产环境应进行来源验证
//
// 相关代码：
//   - internal/service/manager.go - InitManagers() 函数初始化WebSocket服务器
//   - internal/cmd/cmd.go - 注册WebSocket路由
//   - internal/manager/*.go - 各种结果管理器存储执行结果
package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gorilla/websocket"

	"autogo/internal/auth"
	"autogo/internal/consts"
	"autogo/internal/manager"
	"autogo/internal/model/entity"
)

// WebSocketServer 是WebSocket服务器结构体
//
// 业务逻辑：管理所有浏览器节点的WebSocket连接，提供节点注册、消息发送、广播等功能，
// 作为浏览器节点与服务器之间的通信桥梁，支持指令、CDP命令、HTTP请求的执行结果收集和日志消息收集。
//
// 实现方式：使用 map 存储客户端连接，使用读写锁保证并发安全，通过管理器模式管理各种执行结果和日志信息。
//
// 注意事项：
//   - 使用 RWMutex 保证并发安全，读操作使用 RLock，写操作使用 Lock
//   - clients map 的 key 为 nodeID，一个节点只能有一个活跃连接
//   - pendingCleanups 用于跟踪待清理的节点，节点重新上线时可取消清理
//
// 相关代码：
//   - internal/manager/node_manager.go - 节点状态管理
//   - internal/manager/instruction_result_manager.go - 指令结果管理
//   - internal/manager/cdp_result_manager.go - CDP结果管理
//   - internal/manager/http_result_manager.go - HTTP结果管理
//   - internal/manager/log_result_manager.go - 日志结果管理
type WebSocketServer struct {
	// nodeManager 是节点管理器，用于管理所有浏览器节点的状态信息
	nodeManager *manager.NodeManager
	// instructionResultManager 是指令执行结果管理器，用于存储和管理指令执行的结果
	instructionResultManager *manager.InstructionResultManager
	// cdpResultManager 是CDP执行结果管理器，用于存储和管理Chrome DevTools Protocol命令执行的结果
	cdpResultManager *manager.CDPResultManager
	// httpResultManager 是HTTP执行结果管理器，用于存储和管理HTTP请求执行的结果
	httpResultManager *manager.HttpResultManager
	// logResultManager 是日志结果管理器，用于存储和管理节点的日志信息
	logResultManager *manager.LogResultManager
	// upgrader 是WebSocket升级器，用于将HTTP连接升级为WebSocket连接
	upgrader websocket.Upgrader
	// clients 是客户端连接映射表，key为node_id（节点ID），value为客户端连接对象
	// 用于快速查找和访问特定节点的WebSocket连接
	clients map[string]*Client
	// pendingCleanups 是待清理任务映射表，key为node_id（节点ID），value为取消通道
	// 用于跟踪正在等待清理的节点，当节点重新上线时可以取消清理任务
	pendingCleanups map[string]chan struct{}
	// mu 是读写锁，用于保证并发访问时的线程安全
	// 读操作使用RLock，写操作使用Lock
	mu sync.RWMutex
}

// Client 是WebSocket客户端连接结构体
//
// 业务逻辑：表示一个浏览器节点的WebSocket连接实例，封装连接对象、消息通道和上下文，
// 提供消息读取、写入和连接管理功能，支持异步消息发送和连接生命周期管理。
//
// 实现方式：使用独立的上下文管理连接生命周期，使用带缓冲的通道实现异步消息发送，
// 通过 readPump 和 writePump 两个协程实现读写分离。
//
// 注意事项：
//   - nodeID 在登录前为空，登录成功后由 registerClient 设置
//   - sendChan 容量为256，通道满时发送会失败
//   - ctx 和 cancel 用于管理连接生命周期，连接关闭时会取消上下文
//
// 相关代码：
//   - readPump() 方法 - 消息读取协程
//   - writePump() 方法 - 消息写入协程
//   - handleMessage() 方法 - 消息处理逻辑
type Client struct {
	// nodeID 是节点的唯一标识符，用于标识该客户端连接所属的节点
	nodeID string
	// conn 是WebSocket连接对象，用于与客户端进行双向通信
	conn *websocket.Conn
	// ctx 是与连接生命周期绑定的上下文
	ctx context.Context
	// cancel 关闭 ctx 的函数
	cancel context.CancelFunc
	// server 是所属的WebSocket服务器实例，用于访问服务器的方法和资源
	server *WebSocketServer
	// sendChan 是发送消息通道，用于异步发送消息到客户端
	// 通道容量为256，用于缓冲待发送的消息
	sendChan chan []byte
	// closeOnce 保证 close 只执行一次，避免 Cleanup 与 readPump defer 重复关闭导致 panic
	closeOnce sync.Once
}

// NewWebSocketServer 创建并返回一个新的WebSocket服务器实例
//
// 业务逻辑：初始化WebSocket服务器，建立与各种管理器的依赖关系，配置WebSocket升级器参数，
// 为后续的WebSocket连接处理做好准备，确保服务器能够正确处理节点连接和消息传输。
//
// 实现方式：创建 WebSocketServer 结构体实例，初始化各个管理器字段（节点管理器、指令结果管理器、
// CDP结果管理器、HTTP结果管理器、日志结果管理器），配置 upgrader 的缓冲区大小和来源检查函数，
// 初始化客户端映射表和待清理任务映射表。
//
// 注意事项：
//   - CheckOrigin 当前返回 true，允许所有来源连接，生产环境应实现来源验证
//   - 读写缓冲区大小设置为1024字节，可根据实际消息大小调整
//   - 所有管理器参数必须非 nil，否则会导致运行时错误
//
// 相关代码：
//   - internal/service/manager.go - InitManagers() 函数调用此构造函数
//   - HandleWebSocket() 方法 - 使用 upgrader 升级HTTP连接
func NewWebSocketServer(
	nodeManager *manager.NodeManager,
	instructionResultManager *manager.InstructionResultManager,
	cdpResultManager *manager.CDPResultManager,
	httpResultManager *manager.HttpResultManager,
	logResultManager *manager.LogResultManager,
) *WebSocketServer {
	return &WebSocketServer{
		nodeManager:              nodeManager,
		instructionResultManager: instructionResultManager,
		cdpResultManager:         cdpResultManager,
		httpResultManager:        httpResultManager,
		logResultManager:         logResultManager,
		// 配置WebSocket升级器，设置读写缓冲区大小和来源检查函数
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024, // 读缓冲区大小为1024字节
			WriteBufferSize: 1024, // 写缓冲区大小为1024字节
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源的连接（生产环境应该进行来源验证）
			},
		},
		clients:         make(map[string]*Client),       // 初始化客户端映射表
		pendingCleanups: make(map[string]chan struct{}), // 初始化待清理任务映射表
	}
}

// HandleWebSocket 处理WebSocket连接请求
//
// 业务逻辑：接收浏览器的WebSocket连接请求，将HTTP连接升级为WebSocket连接，
// 创建客户端连接对象并启动消息读写协程，建立服务器与浏览器节点之间的实时通信通道。
//
// 实现方式：使用 upgrader 将 HTTP 连接升级为 WebSocket 连接，创建独立的上下文避免请求完成后被取消，
// 创建 Client 实例并启动 readPump 和 writePump 两个协程处理消息读写。
//
// 注意事项：
//   - 连接升级失败时会记录错误日志并返回，不会panic
//   - 创建独立上下文 connCtx，避免请求完成后上下文被取消导致连接断开
//   - 此时 nodeID 还未确定，需要等待客户端发送登录消息后才能注册
//   - 如果客户端在登录前断开连接，不会执行注销操作（nodeID为空）
//
// 相关代码：
//   - internal/cmd/cmd.go - 注册此函数为WebSocket路由处理器
//   - readPump() 方法 - 消息读取协程
//   - writePump() 方法 - 消息写入协程
//   - handleLoginMessage() 方法 - 处理登录消息并设置 nodeID
func (ws *WebSocketServer) HandleWebSocket(r *ghttp.Request) {
	g.Log().Infof(r.GetCtx(), "收到WebSocket连接请求: remote_addr=%s", r.RemoteAddr)

	// 使用升级器将HTTP连接升级为WebSocket连接
	conn, err := ws.upgrader.Upgrade(r.Response.Writer, r.Request, nil)

	if err != nil {
		g.Log().Errorf(r.GetCtx(), "WebSocket升级失败: %v", err)
		return
	}
	g.Log().Infof(r.GetCtx(), "WebSocket连接升级成功: remote_addr=%s", r.RemoteAddr)

	// 为连接创建独立上下文，避免请求完成后 ctx 被取消
	connCtx, cancel := context.WithCancel(context.Background())

	// 创建客户端连接对象（此时nodeID还未确定，需要等待客户端发送login消息后才能确定）
	client := &Client{
		conn:     conn,                   // WebSocket连接对象
		ctx:      connCtx,                // 连接上下文
		cancel:   cancel,                 // 取消函数
		server:   ws,                     // 所属服务器实例
		sendChan: make(chan []byte, 256), // 发送消息通道，容量为256
	}

	// 启动客户端消息读取协程，负责从WebSocket连接读取消息
	go client.readPump(connCtx)
	// 启动客户端消息写入协程，负责向WebSocket连接写入消息
	go client.writePump(connCtx)

	g.Log().Infof(r.GetCtx(), "WebSocket客户端协程已启动: remote_addr=%s", r.RemoteAddr)
}

// registerClient 注册客户端连接
//
// 业务逻辑：将客户端连接注册到服务器，建立节点ID与连接的映射关系，支持节点重连场景，
// 如果节点已有旧连接则先关闭旧连接，如果节点有待清理任务则取消清理任务。
//
// 实现方式：使用写锁保证并发安全，检查是否存在旧连接并关闭，检查是否存在待清理任务并取消，
// 设置 client.nodeID 并添加到 clients map 中。
//
// 注意事项：
//   - 使用写锁 Lock，保证注册过程的原子性
//   - 如果节点已有连接，会先关闭旧连接，避免重复连接
//   - 如果节点有待清理任务，会取消清理任务，表示节点重新上线
//   - 注册成功后，client.nodeID 会被设置，后续可以正常注销
//
// 相关代码：
//   - handleLoginMessage() 方法 - 登录成功后调用此函数注册连接
//   - unregisterClient() 方法 - 注销客户端连接
//   - close() 方法 - 关闭客户端连接
func (ws *WebSocketServer) registerClient(ctx context.Context, nodeID string, client *Client) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	// 如果该节点已有连接，先关闭旧连接（避免重复连接）
	if oldClient, exists := ws.clients[nodeID]; exists {
		g.Log().Infof(ctx, "检测到节点已有连接，关闭旧连接: node_id=%s", nodeID)
		oldClient.close(ctx)
	}

	// 如果该节点有等待中的清理任务，取消清理任务（节点重新上线）
	if cancelChan, exists := ws.pendingCleanups[nodeID]; exists {
		g.Log().Infof(ctx, "节点重新上线，取消清理任务: node_id=%s", nodeID)
		close(cancelChan) // 关闭通道以取消清理任务
		delete(ws.pendingCleanups, nodeID)
	}

	// 设置客户端连接的节点ID
	client.nodeID = nodeID
	// 将客户端连接添加到映射表
	ws.clients[nodeID] = client
	g.Log().Infof(ctx, "客户端已注册: node_id=%s, total_clients=%d", nodeID, len(ws.clients))
}

// unregisterClient 注销客户端连接
//
// 业务逻辑：从服务器中移除客户端连接，关闭连接并清理相关资源，从节点管理器中移除节点，
// 创建延迟清理任务，如果节点在5分钟内未重新上线则执行清理操作（当前实现中清理任务已创建但未实现具体清理逻辑）。
//
// 实现方式：使用写锁保证并发安全，关闭客户端连接，从 clients map 中删除，从节点管理器中移除节点，
// 创建取消通道并添加到 pendingCleanups map 中，用于后续取消清理任务。
//
// 注意事项：
//   - 使用写锁 Lock，保证注销过程的原子性
//   - 如果客户端不存在，只记录日志不执行操作
//   - 创建了延迟清理任务但当前未实现具体清理逻辑，需要后续补充
//   - 节点重新上线时，registerClient 会取消待清理任务
//
// 相关代码：
//   - readPump() 方法 - 连接断开时调用此函数注销连接
//   - registerClient() 方法 - 节点重新上线时取消清理任务
//   - internal/manager/node_manager.go - RemoveNode() 方法移除节点
func (ws *WebSocketServer) unregisterClient(ctx context.Context, nodeID string) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if client, exists := ws.clients[nodeID]; exists {
		g.Log().Infof(ctx, "开始注销客户端连接: node_id=%s", nodeID)
		// 关闭客户端连接
		client.close(ctx)
		// 从客户端映射表中删除
		delete(ws.clients, nodeID)
		// 从节点管理器中移除节点
		ws.nodeManager.RemoveNode(ctx, nodeID)

		// 创建取消通道，用于取消延迟清理任务（节点重连时会 close 以取消）
		cancelChan := make(chan struct{})
		ws.pendingCleanups[nodeID] = cancelChan

		// 启动延迟清理：5 分钟后从 pendingCleanups 移除，避免长期泄漏；若节点重连则 registerClient 会 close(cancelChan) 使本协程提前退出
		go func(nid string, cancelCh chan struct{}) {
			select {
			case <-cancelCh:
				// 节点已重连，registerClient 已从 pendingCleanups 删除并关闭通道，无需再操作
				return
			case <-time.After(5 * time.Minute):
				ws.mu.Lock()
				if _, exists := ws.pendingCleanups[nid]; exists {
					delete(ws.pendingCleanups, nid)
					g.Log().Infof(context.Background(), "pendingCleanups 延迟清理: node_id=%s", nid)
				}
				ws.mu.Unlock()
			}
		}(nodeID, cancelChan)

		g.Log().Infof(ctx, "客户端已注销: node_id=%s, remaining_clients=%d", nodeID, len(ws.clients))
	} else {
		g.Log().Infof(ctx, "注销客户端失败，客户端不存在: node_id=%s", nodeID)
	}
}

// SendToNode 向指定节点发送消息
//
// 业务逻辑：向指定的浏览器节点发送消息，用于下发指令、CDP命令、HTTP请求等任务，
// 或发送登录响应、心跳响应等控制消息，实现服务器到节点的单向通信。
//
// 实现方式：使用读锁查找节点连接，将消息序列化为JSON格式，通过非阻塞方式发送到客户端的发送通道，
// 如果通道已满则返回错误，由调用方决定是否重试。
//
// 注意事项：
//   - 使用读锁 RLock，只读操作不阻塞其他读操作
//   - 节点不在线时返回错误，调用方需要处理节点离线情况
//   - 消息序列化失败时返回错误，通常是消息结构体不支持JSON序列化
//   - 通道已满时返回错误，调用方可以重试或记录日志
//   - 发送是异步的，消息会先进入通道，由 writePump 协程实际发送
//
// 相关代码：
//   - writePump() 方法 - 从发送通道读取消息并发送
//   - handleLoginMessage() 方法 - 发送登录响应消息
//   - handleHeartbeatMessage() 方法 - 发送心跳响应消息
//   - internal/logic/instruction/instruction.go - 发送指令到节点
//   - internal/logic/cdp/cdp.go - 发送CDP命令到节点
//   - internal/logic/http/http.go - 发送HTTP请求到节点
func (ws *WebSocketServer) SendToNode(ctx context.Context, nodeID string, message interface{}) error {
	ws.mu.RLock()
	client, exists := ws.clients[nodeID]
	ws.mu.RUnlock()

	// 检查节点是否在线
	if !exists {
		g.Log().Errorf(ctx, "节点不在线: node_id=%s", nodeID)
		return fmt.Errorf("节点不在线: node_id=%s", nodeID)
	}

	// 将消息序列化为JSON格式
	data, err := json.Marshal(message)

	if err != nil {
		g.Log().Errorf(ctx, "消息序列化失败: %v", err)
		return err
	}

	// 尝试将消息发送到客户端的发送通道，如果通道已满则返回错误
	select {
	case client.sendChan <- data:
		return nil
	default:
		g.Log().Errorf(ctx, "发送消息失败，通道已满: node_id=%s", nodeID)
		return fmt.Errorf("发送消息失败，通道已满: node_id=%s", nodeID)
	}
}

// BroadcastToAll 向所有连接的节点广播消息
//
// 业务逻辑：向所有已连接的浏览器节点广播消息，用于发送全局通知、配置更新等需要所有节点接收的消息，
// 实现一对多的消息分发机制，确保所有节点都能收到相同的消息。
//
// 实现方式：先复制所有客户端连接列表（避免长时间持有锁），将消息序列化为JSON格式，
// 遍历所有客户端并尝试发送消息，如果某个客户端的通道已满则记录警告但继续处理其他客户端。
//
// 注意事项：
//   - 先复制客户端列表再释放锁，避免长时间持有锁影响其他操作
//   - 消息序列化失败时直接返回，不发送任何消息
//   - 某个客户端通道满时只记录警告，不影响其他客户端的消息发送
//   - 广播是异步的，消息会先进入各客户端的发送通道
//   - 广播期间如果有新节点连接，新节点不会收到此消息
//
// 相关代码：
//   - SendToNode() 方法 - 向单个节点发送消息
//   - writePump() 方法 - 实际发送消息到WebSocket连接
func (ws *WebSocketServer) BroadcastToAll(ctx context.Context, message interface{}) {
	// 先复制所有客户端连接，避免长时间持有锁
	ws.mu.RLock()
	clients := make([]*Client, 0, len(ws.clients))
	for _, client := range ws.clients {
		clients = append(clients, client)
	}
	ws.mu.RUnlock()

	// 将消息序列化为JSON格式
	data, err := json.Marshal(message)
	if err != nil {
		g.Log().Errorf(ctx, "消息序列化失败: %v", err)
		return
	}

	// 向所有客户端发送消息，如果某个客户端的通道已满则记录警告但继续发送给其他客户端
	for _, client := range clients {
		select {
		case client.sendChan <- data:
			// 成功发送
		default:
			// 通道已满，记录警告但继续处理其他客户端
			g.Log().Warningf(ctx, "广播消息失败，通道已满: node_id=%s", client.nodeID)
		}
	}
}

// readPump 是客户端消息读取协程
//
// 业务逻辑：持续从WebSocket连接读取消息，处理各种类型的消息（登录、心跳、指令结果、CDP结果、HTTP结果等），
// 维护连接活跃状态，当连接断开时自动清理资源，确保连接异常时能够及时处理。
//
// 实现方式：使用 defer 确保协程退出时注销客户端并关闭连接，设置60秒读取超时和Pong消息处理器，
// 循环读取消息并调用 handleMessage 处理，连接错误时退出循环触发清理。
//
// 注意事项：
//   - 读取超时时间为60秒，超时后连接会自动关闭
//   - Pong消息会重置读取超时时间，实现心跳保活机制
//   - 只有 nodeID 不为空时才执行注销操作，避免登录前断开时的不必要操作
//   - 意外的关闭错误会记录日志，正常关闭不记录错误
//   - 协程退出时会自动关闭WebSocket连接
//
// 相关代码：
//   - writePump() 方法 - 消息写入协程，发送Ping消息触发Pong响应
//   - handleMessage() 方法 - 处理接收到的消息
//   - unregisterClient() 方法 - 注销客户端连接
func (c *Client) readPump(ctx context.Context) {
	defer func() {
		// 协程退出时，注销客户端连接并关闭WebSocket连接
		// 只有当nodeID不为空时才注销（避免在登录前断开连接时执行不必要的操作）
		if c.nodeID != "" {
			c.server.unregisterClient(ctx, c.nodeID)
		}
		c.conn.Close()
	}()

	// 设置读取超时时间为60秒，如果60秒内没有收到消息则连接超时
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	// 设置Pong消息处理器，当收到Pong消息时重置读取超时时间
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// 持续读取消息
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			// 如果是意外的关闭错误（非正常关闭），记录错误日志
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				g.Log().Errorf(ctx, "WebSocket读取错误: %v", err)
			}
			// 发生错误时退出循环，触发defer清理
			break
		}

		// 处理接收到的消息
		c.handleMessage(ctx, message)
	}
}

// writePump 是客户端消息写入协程
//
// 业务逻辑：持续从发送通道读取消息并写入WebSocket连接，实现异步消息发送机制，
// 定期发送Ping消息保持连接活跃，当连接关闭或发生错误时自动关闭连接，确保消息能够及时发送到客户端。
//
// 实现方式：使用 select 监听发送通道和定时器，从通道读取消息并使用 NextWriter 批量写入，
// 每54秒发送一次Ping消息，设置10秒写入超时，通道关闭时发送关闭消息并退出。
//
// 注意事项：
//   - Ping消息间隔为54秒，小于读取超时的60秒，确保连接保持活跃
//   - 写入超时时间为10秒，超时后连接会关闭
//   - 使用 NextWriter 批量发送队列中的消息，提高发送效率
//   - 通道关闭时会发送关闭消息，通知客户端连接即将关闭
//   - 协程退出时会停止定时器并关闭WebSocket连接
//
// 相关代码：
//   - readPump() 方法 - 消息读取协程，接收Pong消息重置读取超时
//   - SendToNode() 方法 - 向发送通道写入消息
//   - BroadcastToAll() 方法 - 向所有客户端发送通道写入消息
func (c *Client) writePump(ctx context.Context) {
	g.Log().Infof(ctx, "WebSocket客户端消息写入协程已启动: node_id=%s", c.nodeID)

	// 创建定时器，每54秒发送一次Ping消息（WebSocket协议建议Ping间隔小于60秒）
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		// 协程退出时，停止定时器并关闭WebSocket连接
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.sendChan:
			// 设置写入超时时间为10秒
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			// 如果通道已关闭，发送关闭消息并退出
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// 获取文本消息写入器
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			// 写入当前消息
			w.Write(message)

			// 批量发送队列中的其他消息，提高效率
			n := len(c.sendChan)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'}) // 使用换行符分隔消息
				w.Write(<-c.sendChan)
			}

			// 关闭写入器，刷新缓冲区
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			// 定时发送Ping消息，保持连接活跃
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage 处理接收到的WebSocket消息
//
// 业务逻辑：解析WebSocket消息的类型，根据消息类型路由到相应的处理函数，
// 实现基于消息类型的消息分发机制，支持登录、心跳、错误、指令结果、CDP结果、HTTP结果、日志消息、Logger控制消息等多种消息类型。
//
// 实现方式：将消息反序列化为 WSMessage 结构体获取消息类型，使用 switch 语句根据消息类型
// 调用相应的处理函数，未知消息类型时记录警告日志。
//
// 注意事项：
//   - 消息解析失败时记录错误日志并返回，不抛出panic
//   - 使用 context.Background() 记录解析错误日志，避免使用可能已取消的上下文
//   - 未知消息类型时只记录警告，不中断连接
//   - 消息类型必须与 consts 包中定义的类型常量一致
//
// 相关代码：
//   - internal/consts/consts.go - 消息类型常量定义
//   - internal/model/entity/websocket.go - WSMessage 结构体定义
//   - handleLoginMessage() 方法 - 处理登录消息
//   - handleHeartbeatMessage() 方法 - 处理心跳消息
//   - handleInstructionsMessage() 方法 - 处理指令结果消息
//   - handleCDPMessage() 方法 - 处理CDP结果消息
//   - handleHTTPMessage() 方法 - 处理HTTP结果消息
//   - handleErrorMessage() 方法 - 处理错误消息
//   - handleLogMessage() 方法 - 处理日志消息
//   - handleLoggerMessage() 方法 - 处理Logger控制消息
func (c *Client) handleMessage(ctx context.Context, message []byte) {
	var msg entity.WSMessage

	// 解析消息为WSMessage结构
	if err := json.Unmarshal(message, &msg); err != nil {
		g.Log().Errorf(context.Background(), "消息解析失败: %v, message=%s", err, string(message))
		return
	}

	// 根据消息类型分发到相应的处理函数
	switch msg.Type {
	case consts.MsgTypeLogin:
		// 处理登录消息
		c.handleLoginMessage(ctx, message)
	case consts.MsgTypeHeartbeat:
		// 处理心跳消息
		c.handleHeartbeatMessage(ctx, message)
	case consts.MsgTypeError:
		// 处理错误消息
		c.handleErrorMessage(ctx, message)
	case consts.MsgTypeInstructions:
		// 处理指令执行结果消息
		c.handleInstructionsMessage(ctx, message)
	case consts.MsgTypeCDP:
		// 处理CDP命令执行结果消息
		c.handleCDPMessage(ctx, message)
	case consts.MsgTypeHTTP:
		// 处理HTTP请求执行结果消息
		c.handleHTTPMessage(ctx, message)
	case consts.MsgTypeLog:
		// 处理日志消息
		c.handleLogMessage(ctx, message)
	case consts.MsgTypeLogger:
		// 处理Logger控制消息
		c.handleLoggerMessage(ctx, message)
	default:
		// 未知消息类型，记录警告
		g.Log().Warningf(ctx, "未知消息类型: %s", msg.Type)
	}
}

// handleLoginMessage 处理登录消息
//
// 业务逻辑：处理浏览器节点的登录请求，验证节点信息并将节点注册到系统中，
// 建立节点ID与WebSocket连接的映射关系，回复登录成功或失败消息，完成节点的身份认证和连接建立。
//
// 实现方式：解析登录消息为 WSLoginRequest 结构体，调用validateNodeToken验证Token有效性，
// 验证通过后创建节点实体并添加到节点管理器，调用 registerClient 注册客户端连接（此时会设置 client.nodeID），构建并发送登录响应消息。
//
// 注意事项：
//   - 节点Token必须来自配置文件jwt.node_tokens，未配置或Token不匹配时拒绝登录
//   - Token验证失败时会发送登录失败响应，但此时 nodeID 还未设置，使用临时方式发送
//   - 添加节点失败时会发送登录失败响应，但此时 nodeID 还未设置，使用临时方式发送
//   - 注册客户端时会关闭旧连接（如果存在），支持节点重连场景
//   - 登录成功后，client.nodeID 会被设置，后续可以正常注销
//   - 发送登录响应失败时只记录日志，不抛出panic
//
// 相关代码：
//   - auth.ValidateToken() 函数 - 验证节点Token有效性
//   - registerClient() 方法 - 注册客户端连接
//   - internal/manager/node_manager.go - AddNode() 方法添加节点
//   - internal/model/entity/websocket.go - WSLoginRequest 和 WSLoginResponse 结构体
//   - internal/consts/consts.go - MsgTypeLogin 消息类型常量
func (c *Client) handleLoginMessage(ctx context.Context, message []byte) {
	var loginMsg entity.WSLoginRequest

	// 解析登录消息
	if err := json.Unmarshal(message, &loginMsg); err != nil {
		g.Log().Errorf(ctx, "登录消息解析失败: %v", err)
		return
	}

	// 业务逻辑：验证节点Token是否在配置文件的允许列表中
	// 实现方式：调用auth.ValidateToken函数，从jwt.node_tokens配置中读取允许的Token列表并验证
	// 注意事项：Token验证失败时拒绝登录，发送失败响应并返回，不继续后续流程
	sessionID, valid := auth.ValidateToken(ctx, loginMsg.Data.NodeToken)
	if !valid {
		// 构建并发送Token验证失败响应消息
		response := entity.WSLoginResponse{
			Type: consts.MsgTypeLogin,
			Data: entity.LoginResponse{
				Success: false,                    // 登录失败
				Message: "登录失败: Token验证失败",        // 失败消息
				Error:   "节点Token不在允许列表中，请检查配置文件", // 错误信息
				NodeID:  loginMsg.Data.NodeID,     // 返回节点ID
			},
		}
		// 尝试发送失败消息（此时nodeID还未设置，使用临时方式发送）
		if data, err := json.Marshal(response); err == nil {
			select {
			case c.sendChan <- data:
			default:
				// 通道已满，记录警告
				g.Log().Warningf(context.Background(), "发送Token验证失败消息时通道已满: node_id=%s", loginMsg.Data.NodeID)
			}
		}
		return
	}

	// 业务逻辑：将sessionID存储到context中，供后续处理使用（包括AddNode）
	// 实现方式：使用context.WithValue创建新的context，将sessionID存储到context中
	// 注意事项：更新ctx以包含sessionID，AddNode和其他后续操作都可以从context中获取sessionID
	ctx = context.WithValue(ctx, consts.CtxKeySessionID, sessionID)

	// 创建节点实体对象
	node := &entity.Node{
		NodeType:  loginMsg.Data.NodeType,  // 节点类型
		NodeID:    loginMsg.Data.NodeID,    // 节点ID
		NodeName:  loginMsg.Data.NodeName,  // 节点名称
		NodeToken: loginMsg.Data.NodeToken, // 节点令牌
	}

	// 将节点添加到节点管理器（内存存储）
	if err := c.server.nodeManager.AddNode(ctx, loginMsg.Data.NodeID, node); err != nil {
		g.Log().Errorf(ctx, "添加节点失败: node_id=%s, error=%v", loginMsg.Data.NodeID, err)
		// 构建并发送登录失败响应消息
		response := entity.WSLoginResponse{
			Type: consts.MsgTypeLogin,
			Data: entity.LoginResponse{
				Success: false,                // 登录失败
				Message: "登录失败: 无法保存节点信息",     // 失败消息
				Error:   err.Error(),          // 错误信息
				NodeID:  loginMsg.Data.NodeID, // 返回节点ID
			},
		}
		// 尝试发送失败消息（此时nodeID还未设置，使用临时方式发送）
		if data, err := json.Marshal(response); err == nil {
			select {
			case c.sendChan <- data:
			default:
				// 通道已满，记录警告
				g.Log().Warningf(context.Background(), "发送登录失败消息时通道已满: node_id=%s", loginMsg.Data.NodeID)
			}
		}
		return
	}

	// 业务逻辑：更新client.ctx以包含sessionID，确保后续WebSocket消息处理都能获取sessionID
	// 实现方式：ctx已经在AddNode之前设置了sessionID，这里只需要更新client.ctx
	// 注意事项：后续所有使用client.ctx的操作都可以通过consts.GetSessionIDFromCtx()获取sessionID
	c.ctx = ctx

	// 注册客户端连接（此时会设置client.nodeID）
	c.server.registerClient(ctx, loginMsg.Data.NodeID, c)

	// 构建并发送登录成功响应消息
	response := entity.WSLoginResponse{
		Type: consts.MsgTypeLogin,
		Data: entity.LoginResponse{
			Success: true,                 // 登录成功
			Message: "login success!",     // 成功消息
			Error:   "",                   // 无错误
			NodeID:  loginMsg.Data.NodeID, // 返回节点ID
		},
	}

	if err := c.server.SendToNode(ctx, c.nodeID, response); err != nil {
		g.Log().Errorf(ctx, "发送登录成功响应消息失败: %v", err)
		return
	}

	g.Log().Infof(ctx, "节点登录成功: node_id=%s, node_name=%s, session_id=%s", loginMsg.Data.NodeID, loginMsg.Data.NodeName, sessionID)
}

// handleHeartbeatMessage 处理心跳消息
//
// 业务逻辑：处理浏览器节点发送的心跳消息，更新节点的TTL（生存时间）延长节点在内存中的过期时间，
// 回复心跳响应消息确认收到心跳，保持连接活跃状态，防止连接因长时间无活动而被关闭。
//
// 实现方式：解析心跳消息为 WSHeartbeatRequest 结构体，调用节点管理器的 UpdateNodeTTL 方法更新节点TTL，
// 构建并发送心跳响应消息，发送失败时记录错误日志。
//
// 注意事项：
//   - 心跳消息解析失败时只记录日志并返回，不中断连接
//   - 更新节点TTL失败不会影响心跳响应，确保连接保持活跃
//   - 发送心跳响应失败时记录错误日志，但不影响节点TTL更新
//   - 心跳消息由客户端定期发送，服务器被动响应
//
// 相关代码：
//   - internal/manager/node_manager.go - UpdateNodeTTL() 方法更新节点TTL
//   - internal/model/entity/websocket.go - WSHeartbeatRequest 和 WSHeartbeatResponse 结构体
//   - internal/consts/consts.go - MsgTypeHeartbeat 消息类型常量
//   - writePump() 方法 - 定期发送Ping消息触发客户端Pong响应
func (c *Client) handleHeartbeatMessage(ctx context.Context, message []byte) {
	var heartbeatMsg entity.WSHeartbeatRequest

	// 解析心跳消息
	if err := json.Unmarshal(message, &heartbeatMsg); err != nil {
		g.Log().Errorf(ctx, "心跳消息解析失败: %v", err)
		return
	}

	// 更新节点的TTL，延长节点在内存中的过期时间
	// 使用 c.ctx 而不是传入的 ctx，因为 c.ctx 包含 sessionID（在登录时设置）
	c.server.nodeManager.UpdateNodeTTL(c.ctx, c.nodeID)

	// 构建并发送心跳响应消息
	response := entity.WSHeartbeatResponse{
		Type: consts.MsgTypeHeartbeat,
		Data: entity.HeartbeatResponse{
			Success: true, // 心跳成功
		},
	}

	if err := c.server.SendToNode(ctx, c.nodeID, response); err != nil {
		g.Log().Errorf(ctx, "发送心跳响应消息失败: %v", err)
	}
}

// handleInstructionsMessage 处理指令执行结果消息
//
// 业务逻辑：处理浏览器节点返回的指令执行结果，将结果存储到指令执行结果管理器中，
// 供HTTP请求通过轮询方式获取结果，实现指令执行的异步结果收集机制。
//
// 实现方式：解析指令结果消息为 WSInstructionsResponse 结构体，如果消息包含执行结果，
// 则调用指令结果管理器的 AddResult 方法存储结果，记录日志信息。
//
// 注意事项：
//   - 消息解析失败时只记录日志并返回，不中断连接
//   - 只有当消息包含结果（Results长度大于0）时才存储，避免存储空结果
//   - 结果存储后由HTTP请求通过轮询方式获取，需要调用方主动查询
//   - 结果管理器可能有容量限制，超出限制时可能丢弃旧结果
//
// 相关代码：
//   - internal/manager/instruction_result_manager.go - AddResult() 方法存储结果
//   - internal/model/entity/websocket.go - WSInstructionsResponse 结构体
//   - internal/model/entity/instruction.go - InstructionResult 结构体
//   - internal/consts/consts.go - MsgTypeInstructions 消息类型常量
//   - internal/logic/instruction/instruction.go - 发送指令到节点并等待结果
func (c *Client) handleInstructionsMessage(ctx context.Context, message []byte) {
	var instructionsMsg entity.WSInstructionsResponse

	// 解析指令执行结果消息
	if err := json.Unmarshal(message, &instructionsMsg); err != nil {
		g.Log().Errorf(ctx, "指令消息解析失败: %v", err)
		return
	}

	// 如果消息包含执行结果，添加到指令执行结果管理器
	if len(instructionsMsg.Data.Results) > 0 {
		// 将指令执行结果添加到管理器，等待HTTP请求获取结果
		c.server.instructionResultManager.AddResult(ctx, &instructionsMsg.Data)
		g.Log().Infof(ctx, "收到指令执行结果: tab_id=%d, result_count=%d", instructionsMsg.Data.TabID, len(instructionsMsg.Data.Results))
	}
}

// handleCDPMessage 处理CDP命令执行结果消息
//
// 业务逻辑：处理浏览器节点返回的Chrome DevTools Protocol（CDP）命令执行结果，
// 将结果存储到CDP执行结果管理器中，供HTTP请求通过轮询方式获取结果，实现CDP命令执行的异步结果收集机制。
//
// 实现方式：解析CDP结果消息为 WSCDPResponse 结构体，转换为 CDPResult 结构体，
// 调用CDP结果管理器的 AddResult 方法存储结果，使用命令ID作为key便于后续查询。
//
// 注意事项：
//   - 消息解析失败时只记录日志并返回，不中断连接
//   - 使用命令ID作为存储key，确保结果能够被正确查询
//   - 结果存储后由HTTP请求通过轮询方式获取，需要调用方主动查询
//   - 结果管理器可能有容量限制，超出限制时可能丢弃旧结果
//
// 相关代码：
//   - internal/manager/cdp_result_manager.go - AddResult() 方法存储结果
//   - internal/model/entity/websocket.go - WSCDPResponse 结构体
//   - internal/model/entity/cdp.go - CDPResult 结构体
//   - internal/consts/consts.go - MsgTypeCDP 消息类型常量
//   - internal/logic/cdp/cdp.go - 发送CDP命令到节点并等待结果
func (c *Client) handleCDPMessage(ctx context.Context, message []byte) {
	var cdpMsg entity.WSCDPResponse

	// 解析CDP命令执行结果消息
	if err := json.Unmarshal(message, &cdpMsg); err != nil {
		g.Log().Errorf(ctx, "CDP消息解析失败: %v", err)
		return
	}

	g.Log().Infof(ctx, "收到CDP命令执行结果: node_id=%s, id=%s, type=%s, success=%v", c.nodeID, cdpMsg.Data.ID, cdpMsg.Data.Type, cdpMsg.Data.Success)

	// 转换为CDPResult结构并添加到管理器，等待HTTP请求获取结果
	result := &entity.CDPResult{
		Type:    cdpMsg.Data.Type,    // CDP命令类型
		ID:      cdpMsg.Data.ID,      // CDP命令ID
		Success: cdpMsg.Data.Success, // 执行是否成功
		Data:    cdpMsg.Data.Data,    // 返回数据
	}

	c.server.cdpResultManager.AddResult(ctx, cdpMsg.Data.ID, result)
}

// handleHTTPMessage 处理HTTP请求执行结果消息
//
// 业务逻辑：处理浏览器节点返回的HTTP请求执行结果，将结果存储到HTTP执行结果管理器中，
// 供HTTP请求通过轮询方式获取结果，实现HTTP请求执行的异步结果收集机制。
//
// 实现方式：解析HTTP结果消息为 WSHTTPResponse 结构体，转换为 HttpResult 结构体，
// 调用HTTP结果管理器的 AddResult 方法存储结果，使用请求ID作为key便于后续查询。
//
// 注意事项：
//   - 消息解析失败时只记录日志并返回，不中断连接
//   - 使用请求ID作为存储key，确保结果能够被正确查询
//   - 结果存储后由HTTP请求通过轮询方式获取，需要调用方主动查询
//   - 结果管理器可能有容量限制，超出限制时可能丢弃旧结果
//
// 相关代码：
//   - internal/manager/http_result_manager.go - AddResult() 方法存储结果
//   - internal/model/entity/websocket.go - WSHTTPResponse 结构体
//   - internal/model/entity/http.go - HttpResult 结构体
//   - internal/consts/consts.go - MsgTypeHTTP 消息类型常量
//   - internal/logic/http/http.go - 发送HTTP请求到节点并等待结果
func (c *Client) handleHTTPMessage(ctx context.Context, message []byte) {
	var httpMsg entity.WSHTTPResponse

	// 解析HTTP请求执行结果消息
	if err := json.Unmarshal(message, &httpMsg); err != nil {
		g.Log().Errorf(ctx, "HTTP消息解析失败: %v", err)
		return
	}

	g.Log().Infof(ctx, "收到HTTP请求执行结果: node_id=%s, id=%s, type=%s, success=%v", c.nodeID, httpMsg.Data.ID, httpMsg.Data.Type, httpMsg.Data.Success)

	// 转换为HttpResult结构并添加到管理器，等待HTTP请求获取结果
	result := &entity.HttpResult{
		Type:    httpMsg.Data.Type,    // HTTP请求类型
		ID:      httpMsg.Data.ID,      // HTTP请求ID
		Success: httpMsg.Data.Success, // 执行是否成功
		Data:    httpMsg.Data.Data,    // 返回数据
	}

	c.server.httpResultManager.AddResult(ctx, httpMsg.Data.ID, result)
}

// handleErrorMessage 处理错误消息
//
// 业务逻辑：处理浏览器节点发送的错误消息，记录节点端的错误信息到服务器日志中，
// 便于排查节点端的问题，实现节点端错误的集中监控和日志记录。
//
// 实现方式：解析错误消息为 WSErrorMessage 结构体，使用日志记录错误信息，
// 包含节点ID、错误类型、错误消息和错误代码等信息。
//
// 注意事项：
//   - 消息解析失败时只记录日志并返回，不中断连接
//   - 错误消息只记录日志，不进行其他处理，不向客户端发送响应
//   - 错误消息由节点主动发送，表示节点端发生了错误
//   - 错误代码和消息内容由节点端定义，服务器只负责记录
//
// 相关代码：
//   - internal/model/entity/websocket.go - WSErrorMessage 结构体
//   - internal/consts/consts.go - MsgTypeError 消息类型常量
func (c *Client) handleErrorMessage(ctx context.Context, message []byte) {
	var errorMsg entity.WSErrorMessage

	// 解析错误消息
	if err := json.Unmarshal(message, &errorMsg); err != nil {
		g.Log().Errorf(ctx, "错误消息解析失败: %v", err)
		return
	}

	// 记录节点错误消息日志
	g.Log().Errorf(ctx, "收到节点错误消息: node_id=%s, error=%s, message=%s, code=%d", c.nodeID, errorMsg.Data.Error, errorMsg.Data.Message, errorMsg.Data.Code)
}

// handleLogMessage 处理日志消息
//
// 业务逻辑：处理浏览器节点发送的日志消息，将日志信息存储到日志结果管理器中，
// 实现远程日志收集和监控功能，便于服务器端统一管理和监控客户端运行状态。
//
// 实现方式：解析日志消息为 WSLogMessage 结构体，提取日志信息（消息、级别、时间戳、来源），
// 如果时间戳未提供则由服务器端生成，调用日志结果管理器的 AddLog 方法存储日志。
//
// 注意事项：
//   - 消息解析失败时只记录日志并返回，不中断连接
//   - 如果时间戳未提供，使用当前时间（毫秒）作为时间戳
//   - 日志消息由客户端主动发送，服务器接收后存储到LogResultManager
//   - 日志级别应该使用标准值（DEBUG、INFO、WARN、ERROR），大小写敏感
//   - 只有登录成功的节点才能发送日志消息（nodeID不为空）
//
// 相关代码：
//   - internal/model/entity/websocket.go - WSLogMessage 结构体
//   - internal/model/entity/log.go - LogEntry 结构体
//   - internal/consts/consts.go - MsgTypeLog 消息类型常量
//   - internal/manager/log_result_manager.go - AddLog() 方法存储日志
func (c *Client) handleLogMessage(ctx context.Context, message []byte) {
	var logMsg entity.WSLogMessage

	// 解析日志消息
	if err := json.Unmarshal(message, &logMsg); err != nil {
		g.Log().Errorf(ctx, "日志消息解析失败: %v", err)
		return
	}

	// 检查节点是否已登录（nodeID不为空）
	if c.nodeID == "" {
		g.Log().Warningf(ctx, "收到未登录节点的日志消息，忽略")
		return
	}

	// 如果时间戳未提供，使用当前时间（毫秒）
	timestamp := logMsg.Data.Timestamp
	if timestamp == 0 {
		timestamp = time.Now().UnixMilli()
	}

	// 构建日志条目
	logEntry := &entity.LogEntry{
		Message:   logMsg.Data.Message,
		Level:     logMsg.Data.Level,
		Timestamp: timestamp,
		Source:    logMsg.Data.Source,
	}

	// 将日志添加到日志结果管理器
	if err := c.server.logResultManager.AddLog(ctx, c.nodeID, logEntry); err != nil {
		g.Log().Errorf(ctx, "添加日志失败: node_id=%s, error=%v", c.nodeID, err)
		return
	}

	g.Log().Debugf(ctx, "收到节点日志消息: node_id=%s, level=%s, message=%s", c.nodeID, logEntry.Level, logEntry.Message)
}

// handleLoggerMessage 处理Logger控制消息
//
// 业务逻辑：处理浏览器节点发送的Logger控制消息，记录节点的Logger状态变化，
// 用于监控和调试，了解客户端Logger的开启和关闭状态。
//
// 实现方式：解析Logger控制消息为 WSLoggerMessage 结构体，记录Logger状态变化日志，
// 当前实现仅记录日志，不进行其他处理，后续可以根据需要扩展功能。
//
// 注意事项：
//   - 消息解析失败时只记录日志并返回，不中断连接
//   - Logger控制消息由客户端主动发送，表示客户端Logger状态发生变化
//   - Enable字段为true表示开启Logger，false表示关闭Logger
//   - 当前实现仅记录日志，不向客户端发送响应
//
// 相关代码：
//   - internal/model/entity/websocket.go - WSLoggerMessage 结构体
//   - internal/consts/consts.go - MsgTypeLogger 消息类型常量
func (c *Client) handleLoggerMessage(ctx context.Context, message []byte) {
	var loggerMsg entity.WSLoggerMessage

	// 解析Logger控制消息
	if err := json.Unmarshal(message, &loggerMsg); err != nil {
		g.Log().Errorf(ctx, "Logger控制消息解析失败: %v", err)
		return
	}

	// 记录Logger状态变化日志
	g.Log().Infof(ctx, "收到节点Logger控制消息: node_id=%s, enable=%v", c.nodeID, loggerMsg.Data.Enable)
}

// close 关闭客户端连接并清理相关资源
//
// 业务逻辑：关闭客户端连接并清理相关资源，包括关闭发送通道、关闭WebSocket连接和取消上下文，
// 确保连接资源能够及时释放，避免资源泄漏，为连接关闭提供统一的清理入口。
//
// 实现方式：关闭发送通道（会触发 writePump 协程退出），关闭WebSocket连接，
// 取消连接级别的上下文（会取消所有使用该上下文的操作），记录关闭日志。
//
// 注意事项：
//   - 关闭发送通道会触发 writePump 协程退出，该协程会发送关闭消息
//   - WebSocket连接关闭失败时记录错误日志，但不影响其他清理操作
//   - cancel 可能为 nil（理论上不应该），需要检查后再调用
//   - 节点和标签页的清理由 unregisterClient 和延迟清理协程负责，不在此函数中处理
//   - 此函数可以被多次调用，但只有第一次调用会生效（通道关闭后再次关闭会panic）
//
// 相关代码：
//   - unregisterClient() 方法 - 注销客户端时调用此函数关闭连接
//   - registerClient() 方法 - 注册新连接时关闭旧连接
//   - readPump() 方法 - 连接断开时调用 unregisterClient 间接调用此函数
func (c *Client) close(ctx context.Context) {
	c.closeOnce.Do(func() {
		// 关闭发送消息通道
		close(c.sendChan)
		// 关闭WebSocket连接
		if err := c.conn.Close(); err != nil {
			g.Log().Errorf(ctx, "关闭WebSocket连接失败: %v", err)
		}

		// 取消连接级别的上下文
		if c.cancel != nil {
			c.cancel()
		}

		g.Log().Infof(ctx, "客户端连接已关闭: node_id=%s", c.nodeID)
	})
}

// Cleanup 在服务关闭时释放所有 WebSocket 客户端连接并清空 pendingCleanups，避免资源泄漏
//
// 业务逻辑：优雅关闭时由 cmd 调用，先清空 clients 与 pendingCleanups 映射表，再关闭每个连接，
// 这样 readPump 的 defer 中调用的 unregisterClient 将发现客户端已不在 map 中而不再重复操作。
func (ws *WebSocketServer) Cleanup(ctx context.Context) {
	ws.mu.Lock()
	clients := make([]*Client, 0, len(ws.clients))
	for _, c := range ws.clients {
		clients = append(clients, c)
	}
	ws.clients = make(map[string]*Client)
	ws.pendingCleanups = make(map[string]chan struct{})
	ws.mu.Unlock()

	for _, c := range clients {
		c.close(ctx)
	}
	g.Log().Infof(ctx, "WebSocket 服务已清理: 已关闭 %d 个客户端", len(clients))
}
