// Package tab 实现了标签页管理相关的控制器
// 控制器层负责接收HTTP请求，调用逻辑层处理业务，并返回响应
package tab

import (
	"context"

	"node/api/tab"
	v1 "node/api/tab/v1"
	logic "node/internal/logic/tab"

	"github.com/gogf/gf/v2/frame/g"
)

// ControllerV1 是标签页控制器V1版本，实现了标签页管理相关的API接口
// 该控制器负责处理标签页相关的HTTP请求，将请求转发给逻辑层处理
type ControllerV1 struct{}

// NewV1 创建并返回一个新的标签页控制器V1实例
// 返回实现了ITabV1接口的控制器实例，用于处理标签页管理的HTTP请求
func NewV1() tab.ITabV1 {
	return &ControllerV1{}
}

// TabList 处理获取标签页列表的HTTP请求
// 接收HTTP请求，调用逻辑层获取指定节点的所有标签页列表，并返回响应
// ctx: 请求上下文，包含请求信息和取消信号
// req: 获取标签页列表的请求参数，包含节点ID
// 返回值: res是标签页列表响应，包含该节点的所有标签页信息；err是错误信息（如果有）
func (c *ControllerV1) TabList(ctx context.Context, req *v1.TabListReq) (res *v1.TabListRes, err error) {
	g.Log().Infof(ctx, "收到获取标签页列表请求: node_id=%s", req.NodeID)
	res, err = logic.New().TabList(ctx, req)
	if err != nil {
		g.Log().Errorf(ctx, "获取标签页列表失败: node_id=%s, error=%v", req.NodeID, err)
	} else {
		g.Log().Infof(ctx, "获取标签页列表成功: node_id=%s, 返回标签页数量: %d", req.NodeID, len(res.List))
	}
	return res, err
}
