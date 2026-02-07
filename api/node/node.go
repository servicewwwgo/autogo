// Package node 定义了节点管理相关的API接口
//
// 业务逻辑：提供节点管理的API接口定义，接收客户端请求并查询节点信息，
// 实现节点列表查询和节点详情查询功能，支持分页查询和按名称查询，满足节点监控和管理需求。
//
// 实现方式：使用GoFrame框架的接口定义模式，定义API接口契约，由控制器层实现接口，
// 通过依赖注入方式注册到路由系统，实现接口与实现的分离，支持接口测试和依赖注入。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 所有业务逻辑都在逻辑层实现，接口层只定义契约
//
// 相关代码：
//   - api/node/v1/node.go - API请求和响应结构定义
//   - internal/controller/node/node.go - 节点控制器实现
//   - internal/logic/node/node.go - 节点管理逻辑层
package node

import (
	v1 "autogo/api/node/v1"
	"context"
)

// INodeV1 是节点管理接口，定义了节点相关的所有API方法
//
// 业务逻辑：定义节点管理API的接口契约，由控制器层实现，用于处理节点管理的HTTP请求，
// 实现API接口与实现的分离，支持依赖注入和接口测试，满足代码分层和可测试性的需求。
//
// 实现方式：使用Go标准接口定义，包含NodeList和NodeDetailByName两个方法，接收请求和响应结构体，
// 返回响应和错误，由控制器层实现接口，通过依赖注入方式注册到路由系统。
//
// 注意事项：
//   - 接口定义由GoFrame CLI工具生成和维护，不应手动编辑
//   - 接口实现由控制器层提供，通过依赖注入注册
//   - 方法签名必须与控制器实现一致
//
// 相关代码：
//   - internal/controller/node/node.go - 节点控制器实现此接口
//   - api/node/v1/node.go - 请求和响应结构体定义
type INodeV1 interface {
	// NodeList 获取浏览器节点的列表（支持分页）
	//
	// 业务逻辑：返回当前系统中已连接的节点信息，包括节点类型、ID、名称和令牌，
	// 实现节点监控和管理功能，支持通过page和pageSize参数进行分页查询，满足节点列表展示的需求。
	//
	// 实现方式：调用逻辑层GetNodeList函数，通过节点管理器查询节点列表，支持分页查询，
	// 返回分页信息和当前页的节点数据，如果节点列表为空则返回空列表。
	//
	// 注意事项：
	//   - 节点列表支持分页查询，默认每页10条，最大100条
	//   - 节点信息包含节点类型、ID、名称和令牌，不包含连接状态和标签页信息
	//   - 节点信息存储在内存中，服务重启后节点信息会丢失
	//
	// 相关代码：
	//   - internal/logic/node/node.go - GetNodeList函数
	//   - internal/manager/node_manager.go - GetAllNodes方法
	NodeList(ctx context.Context, req *v1.NodeListReq) (res *v1.NodeListRes, err error)
	// NodeDetailByName 通过节点名称获取节点详情
	//
	// 业务逻辑：根据节点名称查询节点信息，返回节点的详细信息，用于节点详情查询功能，
	// 实现节点信息的精确查询，支持模糊匹配，满足节点管理和监控场景的需求。
	//
	// 实现方式：调用逻辑层GetNodeDetailByName函数，通过节点管理器按名称查询节点信息，
	// 支持模糊匹配，返回匹配的所有节点信息列表和总数，如果未找到匹配的节点则返回空列表。
	//
	// 注意事项：
	//   - 节点名称查询支持模糊匹配，可能返回多个匹配的节点
	//   - 如果未找到匹配的节点，返回空列表
	//   - 节点信息包含节点类型、ID、名称和令牌，不包含连接状态和标签页信息
	//
	// 相关代码：
	//   - internal/logic/node/node.go - GetNodeDetailByName函数
	//   - internal/manager/node_manager.go - GetNodesByName方法
	NodeDetailByName(ctx context.Context, req *v1.NodeDetailByNameReq) (res *v1.NodeDetailByNameRes, err error)
}
