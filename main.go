// Package main 是应用程序的入口点，负责启动HTTP服务器和WebSocket服务器
// 该程序是一个节点服务，提供WebSocket连接和HTTP API接口，用于管理浏览器节点、标签页、指令执行和CDP命令
package main

import (
	_ "autogo/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"autogo/internal/cmd"
)

// main 是程序的入口函数
// 它初始化上下文并运行主命令，启动HTTP服务器和WebSocket服务器
func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
