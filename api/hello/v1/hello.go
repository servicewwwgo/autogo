// Package v1 定义了Hello示例API的v1版本请求和响应结构
// 包含Hello示例的请求参数和响应数据结构
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// HelloReq 是Hello示例的请求结构
// 该请求不需要任何参数，直接通过GET方法访问即可
type HelloReq struct {
	// Meta 包含路由元数据，定义了API路径、HTTP方法、标签和摘要信息
	// path: API路径为/hello
	// method: HTTP方法为GET
	// tags: API标签为Hello，用于API文档分组
	// summary: API摘要为"You first hello api"
	g.Meta `path:"/hello" tags:"Hello" method:"get" summary:"You first hello api"`
}

// HelloRes 是Hello示例的响应结构
// 返回HTML格式的响应内容
type HelloRes struct {
	// Meta 包含响应元数据，定义了响应内容类型为text/html
	g.Meta `mime:"text/html" example:"string"`
}
