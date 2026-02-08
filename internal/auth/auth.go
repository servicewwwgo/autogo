package auth

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

// ValidateToken 验证token是否在配置的允许列表中
//
// 业务逻辑：从配置文件中读取允许的节点Token列表，验证客户端提供的Token是否在允许列表中，
// 确保只有配置文件中授权的节点才能通过认证（HTTP请求或WebSocket连接），实现基于配置的身份认证机制。
//
// 实现方式：从配置文件的jwt.node_tokens配置项中读取Token映射表（key为token值，value为会话ID），
// 检查客户端提供的Token是否存在于配置中，如果存在则返回对应的会话ID和true，否则返回空字符串和false。
//
// 注意事项：
//   - 配置文件路径为jwt.node_tokens，格式为map[string]string，key为token，value为会话ID
//   - 如果配置文件中没有配置任何token，则拒绝所有请求（生产环境必须配置）
//   - Token必须完全匹配，不支持部分匹配或模糊匹配
//   - 验证失败时记录警告日志，包含Token信息（不记录完整Token以避免日志泄露）
//
// 相关代码：
//   - internal/middleware/jwt_auth.go - JwtAuth() 函数调用此函数验证Token
//   - internal/websocket/server.go - handleLoginMessage() 方法调用此函数验证Token
//   - config.yaml - jwt.node_tokens配置项
//
// Args:
//   - ctx: 上下文对象，用于日志记录和配置读取
//   - token: 客户端提供的token，需要验证是否在配置的允许列表中
//
// Returns:
//   - sessionID: 如果Token有效，返回对应的会话ID；如果无效，返回空字符串
//   - valid: 如果Token有效返回true，否则返回false
func ValidateToken(ctx context.Context, token string) (sessionID string, valid bool) {
	// 业务逻辑：从配置文件中读取所有允许的节点Token配置
	// 实现方式：使用GoFrame配置管理器的MustGet方法，从jwt.node_tokens配置项中读取Token映射表
	// 注意事项：配置格式为map[string]string，key为token值，value为会话ID
	nodeTokensConfig := g.Cfg().MustGet(ctx, "jwt.node_tokens")

	// 业务逻辑：如果配置不存在或为空，拒绝所有请求
	// 实现方式：检查配置是否为nil或空map，如果是则记录错误日志并返回验证失败
	// 注意事项：生产环境必须配置节点Token，未配置时拒绝所有连接以确保安全性
	if nodeTokensConfig == nil || nodeTokensConfig.IsEmpty() {
		g.Log().Error(ctx, "节点Token配置为空，拒绝请求")
		return "", false
	}

	// 业务逻辑：将配置转换为map[string]interface{}格式，便于查找Token
	// 实现方式：使用GoFrame配置的Map方法，将配置转换为map[string]interface{}
	// 注意事项：如果配置格式不正确，转换可能失败，需要处理错误情况
	tokenMap := nodeTokensConfig.Map()
	if len(tokenMap) == 0 {
		g.Log().Error(ctx, "节点Token配置为空map，拒绝请求")
		return "", false
	}

	// 业务逻辑：在配置的Token映射表中查找客户端提供的Token
	// 实现方式：遍历配置的Token映射表，查找匹配的Token，如果找到则返回对应的会话ID
	// 注意事项：Token必须完全匹配，区分大小写
	for tokenKey, sessionIDValue := range tokenMap {
		if tokenKey == token {
			// 业务逻辑：Token验证成功，返回对应的会话ID
			// 实现方式：将配置值转换为字符串，作为会话ID返回
			// 注意事项：会话ID可能为空字符串，调用方需要处理这种情况
			sessionIDStr := g.NewVar(sessionIDValue).String()
			// 记录日志时只显示token的前8个字符，避免完整token泄露
			tokenPrefix := ""
			if len(token) > 8 {
				tokenPrefix = token[:8] + "..."
			} else {
				tokenPrefix = token + "..."
			}
			g.Log().Infof(ctx, "Token验证成功: token=%s, session_id=%s", tokenPrefix, sessionIDStr)
			return sessionIDStr, true
		}
	}

	// 业务逻辑：Token不在配置的允许列表中，验证失败
	// 实现方式：记录警告日志，包含Token的前8个字符（避免完整Token泄露到日志）
	// 注意事项：不记录完整Token以避免安全风险，只记录部分字符用于调试
	tokenPrefix := ""
	if len(token) > 8 {
		tokenPrefix = token[:8] + "..."
	} else {
		tokenPrefix = token + "..."
	}
	g.Log().Warningf(ctx, "Token验证失败: token不在允许列表中 (token前缀: %s)", tokenPrefix)
	return "", false
}
