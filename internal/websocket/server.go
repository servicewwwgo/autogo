// Package websocket 实现了WebSocket服务器功能
// 负责处理浏览器节点的WebSocket连接、消息通信、节点管理、标签页同步、指令和CDP命令的传输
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

	"node/internal/consts"
	"node/internal/manager"
	"node/internal/model/entity"
)

// WebSocketServer 是WebSocket服务器结构体
// 负责处理浏览器节点的WebSocket连接和消息通信，管理节点连接、标签页同步、指令和CDP命令的传输
type WebSocketServer struct {
	// nodeManager 是节点管理器，用于管理所有浏览器节点的状态信息
	nodeManager *manager.NodeManager
	// instructionResultManager 是指令执行结果管理器，用于存储和管理指令执行的结果
	instructionResultManager *manager.InstructionResultManager
	// cdpResultManager 是CDP执行结果管理器，用于存储和管理Chrome DevTools Protocol命令执行的结果
	cdpResultManager *manager.CDPResultManager
	// httpResultManager 是HTTP执行结果管理器，用于存储和管理HTTP请求执行的结果
	httpResultManager *manager.HTTPResultManager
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
// 表示一个浏览器节点的WebSocket连接，包含连接对象、节点ID和消息发送通道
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
}

// NewWebSocketServer 创建并返回一个新的WebSocket服务器实例
// 初始化WebSocket服务器，设置升级器参数和客户端映射表
// nodeManager: 节点管理器实例，用于管理节点状态
// tabManager: 标签页管理器实例，用于管理标签页状态
// instructionResultManager: 指令执行结果管理器实例，用于存储指令执行结果
// cdpResultManager: CDP执行结果管理器实例，用于存储CDP命令执行结果
// httpResultManager: HTTP执行结果管理器实例，用于存储HTTP请求执行结果
// 返回值: 初始化完成的WebSocket服务器实例
func NewWebSocketServer(
	nodeManager *manager.NodeManager,
	instructionResultManager *manager.InstructionResultManager,
	cdpResultManager *manager.CDPResultManager,
	httpResultManager *manager.HTTPResultManager,
) *WebSocketServer {
	return &WebSocketServer{
		nodeManager:              nodeManager,
		instructionResultManager: instructionResultManager,
		cdpResultManager:         cdpResultManager,
		httpResultManager:        httpResultManager,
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
// 将HTTP连接升级为WebSocket连接，创建客户端连接并启动读写协程
// r: HTTP请求对象，包含请求信息和响应写入器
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
// 将客户端连接注册到服务器，如果该节点已有连接则先关闭旧连接
// nodeID: 节点的唯一标识符
// client: 要注册的客户端连接对象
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
// 从服务器中移除客户端连接，关闭连接并清理相关资源
// 启动延迟清理协程，5分钟后如果节点未重新上线则删除相关标签页
// nodeID: 要注销的节点的唯一标识符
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

		// 创建取消通道，用于取消清理任务
		cancelChan := make(chan struct{})
		ws.pendingCleanups[nodeID] = cancelChan

		g.Log().Infof(ctx, "客户端已注销: node_id=%s, remaining_clients=%d", nodeID, len(ws.clients))
	} else {
		g.Log().Infof(ctx, "注销客户端失败，客户端不存在: node_id=%s", nodeID)
	}
}

// SendToNode 向指定节点发送消息
// 查找指定节点的客户端连接，将消息序列化后发送到客户端的发送通道
// nodeID: 目标节点的唯一标识符
// message: 要发送的消息内容，可以是任意可序列化为JSON的对象
// 返回值: 如果发送成功返回nil，如果节点不在线或消息序列化失败或通道已满则返回错误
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
// 遍历所有客户端连接，将消息发送给每个节点
// message: 要广播的消息内容，可以是任意可序列化为JSON的对象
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
// 持续从WebSocket连接读取消息，处理消息并维护连接活跃状态
// 当连接关闭或发生错误时，自动注销客户端并关闭连接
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
// 持续从发送通道读取消息并写入WebSocket连接，同时定期发送Ping消息保持连接活跃
// 当连接关闭或发生错误时，自动关闭连接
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
// 解析消息类型，根据消息类型调用相应的处理函数
// message: 消息内容（JSON格式的字节数组）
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
	case consts.MsgTypeHttp:
		// 处理HTTP请求执行结果消息
		c.handleHTTPMessage(ctx, message)
	default:
		// 未知消息类型，记录警告
		g.Log().Warningf(ctx, "未知消息类型: %s", msg.Type)
	}
}

// handleLoginMessage 处理登录消息
// 解析登录请求，验证节点信息，注册节点和客户端连接，并回复登录成功消息
// message: 登录消息的JSON字节数组
func (c *Client) handleLoginMessage(ctx context.Context, message []byte) {
	var loginMsg entity.WSLoginRequest

	// 解析登录消息
	if err := json.Unmarshal(message, &loginMsg); err != nil {
		g.Log().Errorf(ctx, "登录消息解析失败: %v", err)
		return
	}

	// TODO: 节点Token验证（当前未实现，生产环境应该验证节点Token）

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
				Success: false,               // 登录失败
				Message: "登录失败: 无法保存节点信息", // 失败消息
				Error:   err.Error(),         // 错误信息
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

	g.Log().Infof(ctx, "节点登录成功: node_id=%s, node_name=%s", loginMsg.Data.NodeID, loginMsg.Data.NodeName)
}

// handleHeartbeatMessage 处理心跳消息
// 解析心跳请求，回复心跳响应消息，保持连接活跃，并更新节点的TTL
// message: 心跳消息的JSON字节数组
func (c *Client) handleHeartbeatMessage(ctx context.Context, message []byte) {
	var heartbeatMsg entity.WSHeartbeatRequest

	// 解析心跳消息
	if err := json.Unmarshal(message, &heartbeatMsg); err != nil {
		g.Log().Errorf(ctx, "心跳消息解析失败: %v", err)
		return
	}

	// 更新节点的TTL，延长节点在内存中的过期时间
	c.server.nodeManager.UpdateNodeTTL(ctx, c.nodeID)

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
// 解析指令执行结果消息，将结果添加到指令执行结果管理器
// message: 指令执行结果消息的JSON字节数组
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
// 解析CDP命令执行结果消息，将结果添加到CDP执行结果管理器
// message: CDP命令执行结果消息的JSON字节数组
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
// 解析HTTP请求执行结果消息，将结果添加到HTTP执行结果管理器
// message: HTTP请求执行结果消息的JSON字节数组
func (c *Client) handleHTTPMessage(ctx context.Context, message []byte) {
	var httpMsg entity.WSHTTPResponse

	// 解析HTTP请求执行结果消息
	if err := json.Unmarshal(message, &httpMsg); err != nil {
		g.Log().Errorf(ctx, "HTTP消息解析失败: %v", err)
		return
	}

	g.Log().Infof(ctx, "收到HTTP请求执行结果: node_id=%s, id=%s, type=%s, success=%v", c.nodeID, httpMsg.Data.ID, httpMsg.Data.Type, httpMsg.Data.Success)

	// 转换为HTTPResult结构并添加到管理器，等待HTTP请求获取结果
	result := &entity.HTTPResult{
		Type:    httpMsg.Data.Type,    // HTTP请求类型
		ID:      httpMsg.Data.ID,      // HTTP请求ID
		Success: httpMsg.Data.Success, // 执行是否成功
		Data:    httpMsg.Data.Data,    // 返回数据
	}

	c.server.httpResultManager.AddResult(ctx, httpMsg.Data.ID, result)
}

// handleErrorMessage 处理错误消息
// 解析错误消息，记录错误日志
// message: 错误消息的JSON字节数组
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

// close 关闭客户端连接并清理相关资源
// 关闭发送通道和WebSocket连接
// 注意：节点和标签页的清理由unregisterClient和延迟清理协程负责
func (c *Client) close(ctx context.Context) {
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
}
