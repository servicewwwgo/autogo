// Package cdp 实现了Chrome DevTools Protocol (CDP) 命令执行相关的控制器
// 控制器层负责接收HTTP请求，调用逻辑层处理业务，并返回响应
package cdp

import (
	"context"

	v1 "autogo/api/cdp/v1"
	logic "autogo/internal/logic/cdp"

	"github.com/gogf/gf/v2/frame/g"
)

// CDP 处理执行CDP命令的HTTP请求
//
// 业务逻辑：接收客户端发起的CDP命令执行请求，在指定的远程节点上执行Chrome DevTools Protocol命令，
// 实现浏览器自动化控制功能，支持页面操作、元素查找、脚本执行等CDP功能，满足自动化测试和爬虫需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的CDP方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点必须在线才能执行CDP命令，否则逻辑层会返回错误
//   - CDP命令执行是异步的，通过WebSocket与节点通信
//   - 执行结果通过结果管理器异步返回，默认超时时间为5分钟
//   - 请求参数中的NodeID、Type、ID字段必须有效
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 执行CDP命令的请求参数，包含节点ID和CDP命令信息（Type、ID、Data等）
//
// 返回值：
//   - res: CDP命令执行结果响应，包含命令执行结果和状态信息
//   - err: 错误信息，如果节点不存在、节点离线或执行失败时返回
//
// 相关代码：
//   - internal/logic/cdp/cdp.go - CDP() 方法实现业务逻辑
//   - internal/websocket/server.go - WebSocket服务器处理CDP命令
//   - internal/manager/cdp_result_manager.go - CDP结果管理器
func (c *ControllerV1) CDP(ctx context.Context, req *v1.CDPReq) (res *v1.CDPRes, err error) {
	g.Log().Infof(ctx, "收到执行CDP命令请求: node_id=%s, type=%s, id=%s", req.NodeID, req.Type, req.ID)
	return logic.New().CDP(ctx, req)
}
