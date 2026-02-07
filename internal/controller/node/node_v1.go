package node

import (
	v1 "autogo/api/node/v1"
	logic "autogo/internal/logic/node"
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

// NodeList 处理获取节点列表的HTTP请求
//
// 业务逻辑：接收客户端发起的节点列表查询请求，返回系统中所有节点的列表信息，
// 实现节点监控和管理功能，支持分页查询，满足节点列表展示和分页浏览需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的NodeList方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 分页参数page和pageSize必须有效，page从1开始，pageSize必须大于0
//   - 如果page或pageSize无效，逻辑层会返回错误或使用默认值
//   - 节点列表从节点管理器中获取，包含在线和离线节点
//   - 返回结果包含分页信息（总数、当前页、每页数量）和节点数据列表
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 获取节点列表的请求参数，包含分页信息（page和pageSize）
//
// 返回值：
//   - res: 节点列表响应，包含分页信息和当前页的节点数据
//   - err: 错误信息，如果分页参数无效或其他错误时返回
//
// 相关代码：
//   - internal/logic/node/node.go - NodeList() 方法实现业务逻辑
//   - internal/manager/node_manager.go - 节点管理器
func (c *ControllerV1) NodeList(ctx context.Context, req *v1.NodeListReq) (res *v1.NodeListRes, err error) {
	g.Log().Infof(ctx, "收到获取节点列表请求: page=%d, page_size=%d", req.Page, req.PageSize)
	return logic.New().NodeList(ctx, req)
}

// NodeDetailByName 处理通过节点名称获取节点详情的HTTP请求
//
// 业务逻辑：接收客户端发起的节点详情查询请求，根据节点名称查询节点的详细信息，
// 实现节点详情查看功能，支持通过节点名称快速查找节点信息，满足节点监控和管理需求。
//
// 实现方式：记录请求日志后，直接调用逻辑层的NodeDetailByName方法处理业务逻辑，控制器层不包含任何业务处理，
// 保持分层架构的清晰性，所有业务逻辑都在逻辑层实现。
//
// 注意事项：
//   - 节点名称必须有效，不能为空
//   - 如果节点不存在，逻辑层会返回错误
//   - 节点详情包含节点的所有信息，如ID、名称、状态、连接时间等
//   - 查询是同步的，直接从节点管理器中获取
//
// 参数说明：
//   - ctx: 请求上下文，包含请求信息和取消信号，用于日志记录和请求取消
//   - req: 获取节点详情的请求参数，包含节点名称
//
// 返回值：
//   - res: 节点详情响应，包含节点的详细信息
//   - err: 错误信息，如果节点不存在或其他错误时返回
//
// 相关代码：
//   - internal/logic/node/node.go - NodeDetailByName() 方法实现业务逻辑
//   - internal/manager/node_manager.go - 节点管理器
func (c *ControllerV1) NodeDetailByName(ctx context.Context, req *v1.NodeDetailByNameReq) (res *v1.NodeDetailByNameRes, err error) {
	g.Log().Infof(ctx, "收到通过节点名称获取节点详情请求: node_name=%s", req.NodeName)
	return logic.New().NodeDetailByName(ctx, req)
}
