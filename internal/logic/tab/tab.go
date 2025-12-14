// Package tab 实现了标签页管理相关的业务逻辑
// 逻辑层负责处理具体的业务逻辑，调用服务层获取数据，并转换为API响应格式
package tab

import (
	"context"

	v1 "node/api/tab/v1"
	"node/internal/model/entity"
	"node/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

// sTab 是标签页逻辑实现结构体
// 包含标签页管理相关的所有业务逻辑方法
type sTab struct{}

// New 创建并返回一个新的标签页逻辑实例
// 返回标签页逻辑实现对象，用于处理标签页管理相关的业务逻辑
func New() *sTab {
	return &sTab{}
}

// TabList 获取指定节点的所有标签页列表
// 从标签页管理器获取指定节点的所有标签页信息，转换为API响应格式并返回
// ctx: 请求上下文，用于日志记录和请求取消
// req: 获取标签页列表的请求参数，包含节点ID
// 返回值: res是标签页列表响应，包含该节点的所有标签页信息；err是错误信息（如果有）
func (s *sTab) TabList(ctx context.Context, req *v1.TabListReq) (res *v1.TabListRes, err error) {
	g.Log().Infof(ctx, "开始获取标签页列表: node_id=%s", req.NodeID)
	
	// 从服务层获取标签页管理器实例
	tabManager := service.GetTabManager()
	// 获取指定节点的所有标签页列表
	tabs := tabManager.GetNodeTabs(req.NodeID)
	g.Log().Infof(ctx, "从标签页管理器获取到标签页数量: node_id=%s, tab_count=%d", req.NodeID, len(tabs))

	// 将标签页实体指针转换为标签页实体值，组成响应列表
	list := make([]entity.Tab, 0, len(tabs))

	for _, tab := range tabs {
		list = append(list, *tab)
	}

	// 记录日志，记录成功获取的标签页数量和节点ID
	g.Log().Infof(ctx, "获取标签页列表成功: node_id=%s, tab_count=%d", req.NodeID, len(list))

	// 返回标签页列表响应
	return &v1.TabListRes{List: list}, nil
}
