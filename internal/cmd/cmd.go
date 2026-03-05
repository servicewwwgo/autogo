// Package cmd 定义了应用程序的命令行接口和服务器启动逻辑
//
// 业务逻辑：提供应用程序的入口点和启动流程，统一管理服务器初始化、路由注册和服务启动，
// 确保应用程序能够正确启动并对外提供服务，实现HTTP服务器和WebSocket服务器的统一管理。
//
// 实现方式：使用GoFrame框架的gcmd包定义命令行命令，在命令执行函数中初始化服务并启动服务器，
// 使用路由组机制组织API路由，应用中间件进行统一处理。
//
// 注意事项：
//   - Main命令是应用程序的唯一入口点，必须通过此命令启动应用
//   - 初始化顺序很重要：先初始化管理器，再注册路由，最后启动服务器
//   - 路由注册顺序影响路由匹配，HTTP代理路由应放在最后
//   - 服务器启动后会阻塞运行，直到收到关闭信号
//
// 相关代码：
//   - internal/service/manager.go - InitManagers() 初始化所有管理器
//   - internal/websocket/server.go - WebSocket服务器处理逻辑
//   - internal/controller/*/*.go - 各API控制器实现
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
	"autogo/internal/controller/log"
	"autogo/internal/controller/mcp"
	"autogo/internal/controller/node"
	"autogo/internal/middleware"
	"autogo/internal/service"
)

// Main 是主命令对象，定义了应用程序的启动逻辑
//
// 业务逻辑：定义应用程序的启动流程，包括初始化所有管理器、启动HTTP服务器和WebSocket服务器、
// 注册所有API路由，确保应用程序能够完整启动并对外提供服务。
//
// 实现方式：使用GoFrame的gcmd.Command结构体定义命令，在Func函数中实现启动逻辑，
// 按顺序执行初始化、路由注册和服务器启动操作。
//
// 注意事项：
//   - 命令名称为"main"，通过命令行执行此命令启动应用
//   - 初始化顺序：管理器 -> WebSocket路由 -> HTTP API路由 -> 启动服务器
//   - HTTP API路由分为两组：hello接口无需认证，其他接口需要JWT认证
//   - HTTP代理路由必须放在最后，因为它会匹配所有/api/http/开头的路径
//
// 相关代码：
//   - main.go - 应用程序入口，调用Main命令
//   - internal/service/manager.go - InitManagers() 初始化管理器
var (
	Main = gcmd.Command{
		Name:  "main",                                   // 命令名称
		Usage: "main",                                   // 命令使用说明
		Brief: "start http server and websocket server", // 命令简要描述：启动HTTP服务器和WebSocket服务器
		// Func 是命令执行函数，负责初始化服务并启动服务器
		//
		// 业务逻辑：执行应用程序的完整启动流程，确保所有服务正确初始化并启动
		//
		// 实现方式：按顺序执行初始化管理器、获取服务器实例、注册路由、启动服务器等操作
		//
		// 注意事项：
		//   - 函数执行后会阻塞，直到服务器关闭
		//   - 初始化失败不会返回错误，但会记录日志
		//   - 路由注册顺序影响路由匹配优先级
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			// 业务逻辑：初始化所有核心服务组件（节点管理器、结果管理器等），为后续服务提供基础
			// 实现方式：调用service.InitManagers()统一初始化所有管理器实例
			// 注意事项：必须在注册路由前调用，确保服务实例可用
			service.InitManagers()
			g.Log().Info(ctx, "管理器初始化完成")

			// 业务逻辑：获取WebSocket服务器实例，用于处理浏览器节点的WebSocket连接
			// 实现方式：通过service.GetWebSocketServer()获取全局单例实例
			// 注意事项：返回的实例在InitManagers()调用后一定不为nil
			wsServer := service.GetWebSocketServer()

			// 业务逻辑：获取HTTP服务器实例，用于处理HTTP API请求
			// 实现方式：使用GoFrame的g.Server()获取全局HTTP服务器实例
			// 注意事项：服务器实例是全局单例，所有路由注册到同一个实例
			s := g.Server()

			// 业务逻辑：注册WebSocket路由，允许浏览器节点通过WebSocket连接到服务器
			// 实现方式：使用BindHandler方法将WebSocket路径绑定到HandleWebSocket处理函数
			// 注意事项：WebSocket路由不需要认证中间件，连接建立后再进行身份验证
			s.BindHandler(consts.WebSocketPath, wsServer.HandleWebSocket)
			g.Log().Infof(ctx, "WebSocket服务已启动，路径: %s", consts.WebSocketPath)

			// 业务逻辑：注册HTTP API路由组，组织所有API接口并应用统一的中间件
			// 实现方式：使用Group方法创建路由组，在路由组中注册控制器和中间件
			// 注意事项：路由组内的路由会继承组级别的中间件，hello接口无需认证，其他接口需要JWT认证
			s.Group("/", func(group *ghttp.RouterGroup) {
				// 业务逻辑：注册hello接口，提供健康检查和基础功能，无需认证即可访问
				// 实现方式：直接绑定hello控制器，不应用认证中间件
				// 注意事项：此接口用于测试和健康检查，不需要JWT认证
				group.Bind(
					hello.NewV1(),
				)
				// 业务逻辑：添加JWT认证中间件，保护后续注册的API接口，确保只有授权用户能访问
				// 实现方式：使用Middleware方法注册JwtAuth中间件
				// 注意事项：中间件会按注册顺序执行，认证中间件应先于响应处理中间件
				group.Middleware(middleware.JwtAuth)
				// 业务逻辑：添加响应处理中间件，统一处理API响应格式，确保所有API返回一致的响应结构
				// 实现方式：使用GoFrame内置的MiddlewareHandlerResponse中间件
				// 注意事项：此中间件会自动包装响应数据，统一错误处理格式
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				// 业务逻辑：绑定所有业务API控制器，提供节点管理、指令执行、CDP命令和HTTP请求等功能
				// 实现方式：使用Bind方法批量注册控制器，每个控制器提供一组相关的API接口
				// 注意事项：控制器注册顺序不影响路由匹配，但建议按功能模块组织
				group.Bind(
					mcp.NewV1(),         // MCP服务API：提供MCP JSON-RPC协议支持，需要JWT认证
					node.NewV1(),        // 节点管理API：提供节点列表、创建、删除等操作
					instruction.NewV1(), // 指令API：提供指令执行相关操作
					cdp.NewV1(),         // CDP命令API：提供Chrome DevTools Protocol命令执行操作
					http.NewV1(),        // HTTP请求API：提供HTTP请求执行操作
					log.NewV1(),         // 日志API：提供日志查询和管理操作
				)
				// 业务逻辑：注册HTTP代理路由，将HTTP请求转发到指定的浏览器节点执行
				// 实现方式：使用ALL方法注册所有HTTP方法的路由，匹配/api/http/{node_id}/*路径模式
				// 注意事项：此路由必须放在最后，因为它会匹配所有以/api/http/开头的路径，放在前面会拦截其他路由
				httpController := &http.ControllerV1{}
				group.ALL("/api/http/{node_id}/*", httpController.HTTPProxy)
			})

			g.Log().Info(ctx, "HTTP服务器已启动")
			// 业务逻辑：启动HTTP服务器，开始监听请求并处理，阻塞运行直到服务器关闭
			// 实现方式：调用s.Run()方法启动服务器，该方法会阻塞当前goroutine
			// 注意事项：服务器启动后会一直运行，直到收到关闭信号（如Ctrl+C）或调用关闭方法
			s.Run()

			// 服务关闭后释放各管理器与 WebSocket 资源，避免 goroutine/通道/连接泄漏
			cleanupCtx := context.Background()
			service.GetCDPResultManager().Cleanup(cleanupCtx)
			service.GetHttpResultManager().Cleanup(cleanupCtx)
			service.GetInstructionResultManager().Cleanup(cleanupCtx)
			wsServer.Cleanup(cleanupCtx)
			g.Log().Info(ctx, "所有管理器与 WebSocket 已清理")

			return nil
		},
	}
)
