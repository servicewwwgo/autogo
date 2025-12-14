// Package entity 定义了标签页相关的数据实体结构
// 用于表示浏览器标签页的基本信息，包括ID、索引和URL
package entity

// Tab 表示一个浏览器标签页实体，包含标签页的基本信息
// 标签页属于某个节点，每个标签页可以执行指令和CDP命令
type Tab struct {
	// TabID 是标签页的唯一标识符，用于在系统中唯一标识一个标签页
	TabID int `json:"tabId"`
	// TabIndex 是标签页在浏览器中的索引位置，从0开始计数
	TabIndex int `json:"tabIndex"`
	// URL 是标签页当前加载的网页地址
	URL string `json:"url"`
}
