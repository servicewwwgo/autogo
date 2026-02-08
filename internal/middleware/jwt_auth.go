// Package middleware 提供HTTP请求中间件
//
// 业务逻辑：为HTTP请求提供统一的认证和授权机制，保护API接口免受未授权访问，
// 确保只有持有有效JWT token的客户端才能访问受保护的资源。
//
// 实现方式：使用GoFrame框架的中间件机制，在HTTP请求处理前进行JWT token验证，
// 支持从配置文件和请求header中获取token，支持多种header格式和Bearer格式。
//
// 注意事项：
//   - 如果配置文件中未设置JWT token，会跳过认证（适用于开发环境）
//   - 支持多种header名称：Authorization、X-Auth-Token、Token
//   - 支持Bearer格式的token（自动提取"Bearer "前缀后的内容）
//   - token验证失败会返回401未授权错误，不会继续处理请求
//
// 相关代码：
//   - internal/cmd/cmd.go - 注册路由时使用此中间件
//   - config.yaml - JWT token配置文件
package middleware

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"autogo/internal/auth"
	"autogo/internal/consts"
)


// JwtAuth JWT认证中间件
//
// 业务逻辑：验证HTTP请求的header中是否包含有效的节点token，确保只有授权用户才能访问API接口，
// 保护系统资源免受未授权访问，实现基于token的身份认证机制，与WebSocket登录使用相同的认证方式。
//
// 实现方式：从配置文件的jwt.node_tokens配置项中读取允许的token列表，从请求header中提取客户端提供的token
// （支持多种header名称），验证token是否在允许列表中，如果验证通过则将对应的sessionID写入context并允许请求继续。
//
// 注意事项：
//   - 使用与WebSocket登录相同的认证方式，从jwt.node_tokens配置中读取token列表
//   - 如果配置文件中未配置任何token，会拒绝所有请求（生产环境必须配置）
//   - 支持多种header名称：Authorization、X-Auth-Token、Token，按顺序尝试获取
//   - 如果Authorization header使用Bearer格式（"Bearer <token>"），会自动提取token部分
//   - token为空或不在允许列表中时，返回401未授权错误并终止请求处理
//   - 验证通过后会将sessionID写入context，后续处理可以通过consts.GetSessionIDFromCtx()获取
//   - 验证通过后会调用r.Middleware.Next()继续处理请求
//
// 相关代码：
//   - internal/cmd/cmd.go - 路由注册时使用此中间件进行认证
//   - internal/websocket/server.go - WebSocket登录使用相同的认证方式
//   - internal/auth/auth.go - ValidateToken() 函数提供统一的token验证逻辑
//   - config.yaml - jwt.node_tokens配置项
//   - internal/consts/consts.go - GetSessionIDFromCtx() 函数获取sessionID
//
// Args:
//   - r: HTTP请求对象，包含请求header和响应写入器
func JwtAuth(r *ghttp.Request) {
	ctx := r.Context()

	// 业务逻辑：从请求header中提取客户端提供的token，支持多种header名称以提升兼容性
	// 实现方式：按优先级顺序尝试从Authorization、X-Auth-Token、Token三个header中获取token
	// 注意事项：如果多个header都存在，优先使用Authorization header的值
	token := r.Header.Get("Authorization")

	if token == "" {
		token = r.Header.Get("X-Auth-Token")
	}

	if token == "" {
		token = r.Header.Get("Token")
	}

	// 业务逻辑：如果Authorization header使用Bearer格式，提取实际的token值
	// 实现方式：检查token是否以"Bearer "开头（7个字符），如果是则提取后面的token部分
	// 注意事项：只处理以"Bearer "开头的token，其他格式保持不变
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	// 业务逻辑：验证客户端是否提供了token，如果未提供则拒绝请求
	// 实现方式：检查token是否为空，如果为空则返回401未授权错误并终止请求
	// 注意事项：空token表示客户端未提供认证信息，必须拒绝请求
	if token == "" {
		g.Log().Warning(ctx, "请求缺少token")
		r.Response.WriteStatus(401, "Unauthorized: Missing token")
		return
	}

	// 业务逻辑：验证客户端提供的token是否在配置的允许列表中，确保只有授权客户端能访问
	// 实现方式：调用auth.ValidateToken函数，从jwt.node_tokens配置中读取允许的token列表并验证
	// 注意事项：token必须完全匹配，区分大小写，验证失败时拒绝请求
	sessionID, valid := auth.ValidateToken(ctx, token)
	if !valid {
		g.Log().Warningf(ctx, "Token验证失败: token不在允许列表中")
		r.Response.WriteStatus(401, "Unauthorized: Invalid token")
		return
	}

	// 业务逻辑：token验证通过，将sessionID存储到context中，供后续处理使用
	// 实现方式：使用context.WithValue创建新的context，将sessionID存储到context中，并更新请求的context
	// 注意事项：后续所有使用此context的操作都可以通过consts.GetSessionIDFromCtx()获取sessionID
	ctx = context.WithValue(ctx, consts.CtxKeySessionID, sessionID)
	r.SetCtx(ctx)

	// 业务逻辑：token验证通过，允许请求继续处理，调用下一个中间件或路由处理器
	// 实现方式：记录调试日志并调用r.Middleware.Next()继续请求处理链
	// 注意事项：只有token验证通过才会执行到此，后续的中间件和路由处理器可以安全地处理请求
	g.Log().Debugf(ctx, "Token验证通过: session_id=%s", sessionID)
	r.Middleware.Next()
}
