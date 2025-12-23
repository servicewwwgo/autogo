// Package middleware 提供HTTP请求中间件
// 包括JWT认证中间件，用于验证HTTP请求的权限
package middleware

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// JwtAuth JWT认证中间件
// 验证HTTP请求的header中是否包含有效的JWT token
// 如果token不存在或无效，返回401未授权错误
func JwtAuth(r *ghttp.Request) {
	ctx := r.Context()

	// 从配置文件中获取JWT token
	expectedToken := g.Cfg().MustGet(ctx, "jwt.token", "").String()

	// 如果配置中没有设置token，跳过认证（开发环境）
	if expectedToken == "" {
		g.Log().Warning(ctx, "JWT token未配置，跳过认证")
		r.Middleware.Next()
		return
	}

	// 从请求header中获取token
	// 支持多种header名称：Authorization, X-Auth-Token, Token
	token := r.Header.Get("Authorization")

	if token == "" {
		token = r.Header.Get("X-Auth-Token")
	}

	if token == "" {
		token = r.Header.Get("Token")
	}

	// 如果Authorization header使用Bearer格式，提取token
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	// 验证token是否匹配
	if token == "" {
		g.Log().Warning(ctx, "请求缺少JWT token")
		r.Response.WriteStatus(401, "Unauthorized: Missing token")
		return
	}

	if token != expectedToken {
		g.Log().Warningf(ctx, "JWT token验证失败，期望: %s, 实际: %s", expectedToken, token)
		r.Response.WriteStatus(401, "Unauthorized: Invalid token")
		return
	}

	// token验证通过，继续处理请求
	g.Log().Debug(ctx, "JWT token验证通过")
	r.Middleware.Next()
}
