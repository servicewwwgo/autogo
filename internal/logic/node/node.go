// Package node 实现了节点管理相关的业务逻辑
//
// 业务逻辑：提供节点查询和管理功能，包括获取节点列表（支持分页）、通过节点名称查询节点详情等，
// 作为控制器层和服务层之间的桥梁，处理业务规则和数据转换，确保API响应格式的一致性。
//
// 实现方式：使用GoFrame框架的分层架构，逻辑层调用服务层获取数据，将实体对象转换为API响应格式，
// 处理业务规则和错误情况，返回标准化的API响应。
//
// 注意事项：
//   - 逻辑层不直接访问数据存储，所有数据通过服务层获取
//   - 节点数据来自内存缓存，应用重启后数据会丢失
//   - 分页参数从1开始，如果页码超出范围会返回空列表
//
// 相关代码：
//   - internal/controller/node/node.go - 控制器层调用逻辑层方法
//   - internal/service/manager.go - 服务层提供节点管理器实例
//   - internal/manager/node_manager.go - 节点管理器实现
package node

import (
	"context"
	"fmt"

	v1 "autogo/api/node/v1"
	"autogo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sNode 是节点逻辑实现结构体
//
// 业务逻辑：封装节点管理相关的所有业务逻辑方法，提供节点查询和管理功能
//
// 实现方式：使用空结构体实现，所有方法都是值接收者，无需维护状态
//
// 注意事项：
//   - 结构体不包含任何字段，所有方法都是无状态的
//   - 通过New()函数创建实例，符合GoFrame框架的规范
type sNode struct{}

// New 创建并返回一个新的节点逻辑实例
//
// 业务逻辑：创建节点逻辑层的实例，供控制器层调用，实现依赖注入和实例管理
//
// 实现方式：返回sNode结构体的新实例
//
// 注意事项：
//   - 返回的实例是线程安全的，可以并发使用
//   - 每次调用都返回新实例，但实例之间没有区别
//
// Returns:
//   - *sNode: 节点逻辑实现对象，用于处理节点管理相关的业务逻辑
func New() *sNode {
	return &sNode{}
}

// NodeList 获取节点的列表（支持分页）
//
// 业务逻辑：提供节点列表查询功能，支持分页展示，避免一次性加载所有节点导致性能问题，
// 适用于节点管理界面和API接口，提升用户体验和系统性能。
//
// 实现方式：从服务层获取节点管理器实例，调用GetAllNodeByPage()方法获取分页节点数据，
// 将节点实体对象转换为API响应格式的节点信息列表，返回包含分页信息的响应对象。
//
// 注意事项：
//   - 页码从1开始，如果页码超出范围，返回空列表和总数
//   - 返回的节点列表长度可能小于pageSize（如果当前页的节点不足）
//   - 节点数据来自内存缓存，只返回在线节点
//   - 如果total为0，返回空列表而不是nil
//
// 相关代码：
//   - internal/controller/node/node.go - 控制器调用此方法处理API请求
//   - internal/manager/node_manager.go - GetAllNodeByPage() 方法实现分页查询
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 获取节点列表的请求参数，包含分页信息（page和pageSize）
//
// Returns:
//   - res: 节点列表响应，包含分页信息和当前页的节点数据
//   - err: 错误信息（如果有）
func (s *sNode) NodeList(ctx context.Context, req *v1.NodeListReq) (res *v1.NodeListRes, err error) {

	page := req.Page
	pageSize := req.PageSize

	g.Log().Infof(ctx, "开始获取节点列表: page=%d, page_size=%d", page, pageSize)

	// 业务逻辑：从服务层获取节点管理器实例，用于查询节点数据
	// 实现方式：调用service.GetNodeManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	nodeManager := service.GetNodeManager()

	// 业务逻辑：获取分页的节点列表，支持大量节点的分页展示
	// 实现方式：调用节点管理器的GetAllNodeByPage()方法，传入分页参数
	// 注意事项：返回的节点列表已按节点ID排序，保证顺序一致性
	allNodes, total := nodeManager.GetAllNodeByPage(ctx, page, pageSize)

	// 业务逻辑：将节点实体对象转换为API响应格式，确保API响应结构的一致性
	// 实现方式：遍历节点实体列表，提取需要的字段（NodeType、NodeID、NodeName、NodeToken）并构建响应对象
	// 注意事项：只提取API需要的字段，不暴露内部实现细节
	list := make([]v1.NodeInfo, 0, len(allNodes))

	for _, node := range allNodes {
		list = append(list, v1.NodeInfo{
			NodeType:  node.NodeType,
			NodeID:    node.NodeID,
			NodeName:  node.NodeName,
			NodeToken: node.NodeToken,
		})
	}

	// 业务逻辑：记录操作日志，便于问题排查和性能监控
	// 实现方式：使用GoFrame日志记录成功获取的节点数量和分页信息
	// 注意事项：日志级别为Info，包含关键信息但不包含敏感数据
	g.Log().Infof(ctx, "获取节点列表成功: total=%d, page=%d, page_size=%d, returned=%d", len(allNodes), page, pageSize, len(list))

	// 业务逻辑：返回节点列表响应，包含分页信息和节点数据，供前端展示
	// 实现方式：构建包含Total、Page、PageSize和List字段的响应对象
	// 注意事项：即使列表为空也要返回响应对象，而不是nil
	return &v1.NodeListRes{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		List:     list,
	}, nil
}

// NodeDetailByName 通过节点名称获取节点详情
//
// 业务逻辑：提供通过节点名称查询节点详情的功能，允许用户使用更友好的节点名称而非节点ID，
// 提升用户体验，支持节点管理界面和API接口的节点查询需求。
//
// 实现方式：从服务层获取节点管理器实例，调用GetNodeByName()方法根据节点名称查询节点，
// 如果节点不存在则返回错误，如果存在则转换为API响应格式并返回。
//
// 注意事项：
//   - 节点名称到节点ID的映射是一对一关系，如果多个节点使用相同名称，只返回最后一个
//   - 如果节点不存在，返回错误而不是空响应
//   - 返回的响应格式与NodeList一致，便于前端统一处理
//
// 相关代码：
//   - internal/controller/node/node.go - 控制器调用此方法处理API请求
//   - internal/manager/node_manager.go - GetNodeByName() 方法实现名称查询
//
// Args:
//   - ctx: 请求上下文，用于日志记录和请求取消
//   - req: 获取节点详情的请求参数，包含节点名称
//
// Returns:
//   - res: 节点详情响应，包含匹配的节点信息列表（通常只有一个节点）
//   - err: 错误信息（如果节点不存在或其他错误）
func (s *sNode) NodeDetailByName(ctx context.Context, req *v1.NodeDetailByNameReq) (res *v1.NodeDetailByNameRes, err error) {
	nodeName := req.NodeName

	g.Log().Infof(ctx, "开始通过节点名称获取节点详情: node_name=%s", nodeName)

	// 业务逻辑：从服务层获取节点管理器实例，用于查询节点数据
	// 实现方式：调用service.GetNodeManager()获取全局单例实例
	// 注意事项：返回的实例在InitManagers()调用后一定不为nil
	nodeManager := service.GetNodeManager()

	// 业务逻辑：根据节点名称查询节点信息，支持通过名称快速定位节点
	// 实现方式：调用节点管理器的GetNodeByName()方法，使用节点名称映射表查找节点ID
	// 注意事项：如果节点不存在，exists为false，需要返回错误
	node, exists := nodeManager.GetNodeByName(ctx, nodeName)

	if !exists {
		g.Log().Warningf(ctx, "节点不存在: node_name=%s", nodeName)
		return nil, fmt.Errorf("节点不存在: node_name=%s", nodeName)
	}

	g.Log().Infof(ctx, "通过节点名称获取节点详情成功: node_name=%s", nodeName)

	// 业务逻辑：返回节点详情响应，保持与NodeList一致的响应格式
	// 实现方式：将节点实体对象转换为API响应格式，构建包含单个节点的列表响应
	// 注意事项：响应格式与NodeList一致，Total为1，List包含一个节点信息
	return &v1.NodeDetailByNameRes{
		List:  []v1.NodeInfo{{NodeType: node.NodeType, NodeID: node.NodeID, NodeName: node.NodeName, NodeToken: node.NodeToken}},
		Total: 1,
	}, nil
}
