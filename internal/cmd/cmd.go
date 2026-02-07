// Package cmd 定义了应用程序的命令行接口和服务器启动逻辑
// 负责初始化各种管理器、启动HTTP服务器和WebSocket服务器，并注册所有API路由
package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"autogo/internal/consts"
	"autogo/internal/controller/cdp"
	"autogo/internal/controller/hello"
	"autogo/internal/controller/http"
	"autogo/internal/controller/instruction"
	"autogo/internal/controller/node"
	"autogo/internal/middleware"
	"autogo/internal/service"
)

// Main 是主命令对象，定义了应用程序的启动逻辑
// 该命令会初始化所有管理器（节点管理器、标签页管理器、指令结果管理器、CDP结果管理器）
// 然后启动HTTP服务器和WebSocket服务器，并注册所有API路由
var (
	Main = gcmd.Command{
		Name:  "main",                                   // 命令名称
		Usage: "main",                                   // 命令使用说明
		Brief: "start http server and websocket server", // 命令简要描述：启动HTTP服务器和WebSocket服务器
		// Func 是命令执行函数，负责初始化服务并启动服务器
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			// 初始化所有管理器（节点管理器、标签页管理器、指令结果管理器、CDP结果管理器）
			service.InitManagers()
			g.Log().Info(ctx, "管理器初始化完成")

			// 获取WebSocket服务器实例
			wsServer := service.GetWebSocketServer()

			// 获取HTTP服务器实例
			s := g.Server()

			// 注册WebSocket路由，处理WebSocket连接请求
			s.BindHandler(consts.WebSocketPath, wsServer.HandleWebSocket)
			g.Log().Infof(ctx, "WebSocket服务已启动，路径: %s", consts.WebSocketPath)

			// 注册HTTP API路由组，所有API都使用统一的响应中间件和JWT认证中间件
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Bind(
					hello.NewV1(),
				)
				// 添加JWT认证中间件，验证请求的token
				group.Middleware(middleware.JwtAuth)
				// 添加响应处理中间件，统一处理API响应格式
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				// 绑定所有API控制器
				group.Bind(
					node.NewV1(),        // 节点管理API：提供节点列表、创建、删除等操作
					instruction.NewV1(), // 指令API：提供指令执行相关操作
					cdp.NewV1(),         // CDP命令API：提供Chrome DevTools Protocol命令执行操作
					http.NewV1(),        // HTTP请求API：提供HTTP请求执行操作
				)
				// 注册HTTP代理路由，处理所有HTTP方法的请求到 /api/http/{node_id}/* 路径
				// 这个路由需要放在最后，因为它会匹配所有以 /api/http/ 开头的路径
				httpController := &http.ControllerV1{}
				group.ALL("/api/http/{node_id}/*", httpController.HTTPProxy)
			})

			g.Log().Info(ctx, "HTTP服务器已启动")
			// 启动HTTP服务器，阻塞运行直到服务器关闭
			s.Run()
			return nil
		},
	}
)
