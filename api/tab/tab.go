// Package tab 定义了标签页管理相关的API接口
// 提供标签页列表查询等功能，用于HTTP API层
package tab

import (
	"context"
	"node/api/tab/v1"
)

// ITabV1 是标签页管理接口，定义了标签页相关的所有API方法
// 该接口由控制器层实现，用于处理标签页管理的HTTP请求
type ITabV1 interface {
	// TabList 获取指定节点的所有标签页列表
	// 根据节点ID查询该节点下所有标签页的信息，包括标签页ID、索引和URL
	// ctx: 请求上下文，用于传递请求信息和取消信号
	// req: 获取标签页列表的请求参数，包含节点ID
	// 返回值: res是标签页列表响应，包含该节点的所有标签页信息；err是错误信息（如果有）
	TabList(ctx context.Context, req *v1.TabListReq) (res *v1.TabListRes, err error)
}

