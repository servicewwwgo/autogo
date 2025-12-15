// Package entity 定义了指令相关的数据实体结构
// 包括指令本身的结构、指令执行结果的结构，以及结果列表的结构
package entity

import (
	"encoding/json"
	"fmt"
)

// Instruction 表示一个待执行的指令实体
// 指令包含执行参数（延迟、重试、超时等）和指令数据，用于在指定的标签页上执行操作
type Instruction struct {
	// InstructionID 是指令的唯一标识符，用于跟踪和识别指令
	InstructionID string `json:"instructionID"`
	// TabID 是目标标签页的ID，指定指令在哪个标签页上执行
	TabID int `json:"tabId"`
	// Type 是指令的类型，用于区分不同类型的操作（如点击、输入、导航等）
	Type string `json:"type"`
	// Delay 是执行前的延迟时间，格式为字符串，表示延迟的时长
	Delay int `json:"delay,omitempty"`
	// Retry 是重试次数，当指令执行失败时，可以重试的次数
	Retry int `json:"retry,omitempty"`
	// Timeout 是超时时间，如果指令在指定时间内未完成，将被视为超时
	Timeout int `json:"timeout,omitempty"`
	// IgnoreError 表示是否忽略错误，如果为true，即使执行失败也不会抛出异常
	IgnoreError bool `json:"ignoreError,omitempty"`
	// CreatedAt 是指令创建的时间戳，用于记录指令的创建时间
	CreatedAt int64 `json:"created_at,omitempty"`
	// 结果保留时间
	ResultRetentionTime int64 `json:"resultRetentionTime,omitempty"`
}

// NavigateInstruction 表示导航指令
// 包含导航所需的参数和选项
type NavigateInstruction struct {
	Instruction
	// URL 是导航的URL，指定要导航到的URL地址
	URL string `json:"url"`
}

// ExecuteScriptInstruction 表示执行脚本指令
// 包含执行脚本所需的参数和选项
type ExecuteScriptInstruction struct {
	Instruction
	// Expression 是执行的表达式，指定要执行的表达式内容
	Expression string `json:"expression"`
	// ObjectGroup 是对象组，指定要执行的对象组
	ObjectGroup string `json:"objectGroup,omitempty"`
	// IncludeCommandLineAPI 是是否包含命令行API，指定是否包含命令行API
	IncludeCommandLineAPI bool `json:"includeCommandLineAPI,omitempty"`
	// Silent 是是否静默，指定是否静默
	Silent bool `json:"silent,omitempty"`
	// ContextID 是上下文ID，指定要执行的上下文ID
	ContextID any `json:"contextId,omitempty"`
	// ReturnByValue 是是否返回值，指定是否返回值
	ReturnByValue bool `json:"returnByValue,omitempty"`
	// GeneratePreview 是是否生成预览，指定是否生成预览
	GeneratePreview bool `json:"generatePreview,omitempty"`
	// UserGesture 是是否用户手势，指定是否用户手势
	UserGesture bool `json:"userGesture,omitempty"`
	// AwaitPromise 是是否等待Promise，指定是否等待Promise
	AwaitPromise bool `json:"awaitPromise,omitempty"`
	// ThrowOnSideEffect 是是否抛出侧效应，指定是否抛出侧效应
	ThrowOnSideEffect bool `json:"throwOnSideEffect,omitempty"`
	// DisableBreaks 是是否禁用断点，指定是否禁用断点
	DisableBreaks bool `json:"disableBreaks,omitempty"`
	// ReplMode 是是否repl模式，指定是否repl模式
	ReplMode bool `json:"replMode,omitempty"`
	// AllowUnsafeEvalBlockedByCSP 是是否允许unsafe eval blocked by CSP，指定是否允许unsafe eval blocked by CSP
	AllowUnsafeEvalBlockedByCSP bool `json:"allowUnsafeEvalBlockedByCSP,omitempty"`
	// UniqueContextID 是唯一上下文ID，指定唯一上下文ID
	UniqueContextID string `json:"uniqueContextId,omitempty"`
	// SerializationOptions 是序列化选项，指定序列化选项
	SerializationOptions any `json:"serializationOptions,omitempty"`
}

// ElementData 表示元素数据
// 包含元素的ID、类型、标签、文本、属性、子元素等
type ElementData struct {
	// TabID 是标签页ID
	TabID int `json:"tabId"`
	// Name 是元素名称
	Name string `json:"name"`
	// Description 是元素描述
	Description string `json:"description"`
	// Backup 是元素备注
	Backup string `json:"backup,omitempty"`
	// Selector 是元素选择器
	Selector string `json:"selector"`
	// SelectorType 是元素选择器类型
	SelectorType string `json:"selectorType"`
	// ParentName 是父元素名称
	ParentName string `json:"parentName,omitempty"`
	// ChildrenName 是子元素名称
	ChildrenName string `json:"childrenName,omitempty"`
	// SiblingName 是兄弟元素名称
	SiblingName string `json:"siblingName,omitempty"`
	// SiblingOffset 是兄弟元素偏移量
	SiblingOffset int `json:"siblingOffset,omitempty"`
}

// FindElementInstruction 表示查找元素指令
// 包含查找元素所需的参数和选项
type FindElementInstruction struct {
	Instruction
	// ElementData 是元素数据
	ElementData ElementData `json:"elementData"`
}

// InputInstruction 表示输入指令
// 包含输入所需的参数和选项
type InputInstruction struct {
	Instruction
	// ElementName 是元素名称
	ElementName string `json:"elementName"`
	// Text 是输入的文本，指定要输入的文本
	Text string `json:"text"`
	// Clear 是是否清除，指定是否清除
	Clear bool `json:"clear,omitempty"`
}

// KeyboardInstruction 表示键盘指令
// 包含键盘所需的参数和选项
type KeyboardInstruction struct {
	Instruction
	// ElementName 是元素名称
	ElementName string `json:"elementName,omitempty"`
	// action 是动作，指定要动作
	Action string `json:"action"`
	// Key 是按键，指定要按键
	Key string `json:"key"`
}

// MouseInstruction 表示鼠标指令
// 包含鼠标所需的参数和选项
type MouseInstruction struct {
	Instruction
	// ElementName 是元素名称
	ElementName string `json:"elementName,omitempty"`
	// Action 是动作，指定要动作
	Action string `json:"action"`
	// Simulate 是是否模拟，指定是否模拟
	Simulate string `json:"simulate"`
	// X 是鼠标X坐标，指定要鼠标X坐标
	X int `json:"x,omitempty"`
	// Y 是鼠标Y坐标，指定要鼠标Y坐标
	Y int `json:"y,omitempty"`
}

// GetAttributeInstruction 表示获取属性指令
// 包含获取属性所需的参数和选项
type GetAttributeInstruction struct {
	Instruction
	// ElementName 是元素名称
	ElementName string `json:"elementName"`
	// Attribute 是属性，指定要属性
	Attribute string `json:"attribute,omitempty"`
	// Usage 是使用方式，指定要使用方式
	Usage string `json:"usage,omitempty"`
}

// SetAttributeInstruction 表示设置属性指令
// 包含设置属性所需的参数和选项
type SetAttributeInstruction struct {
	Instruction
	// ElementName 是元素名称
	ElementName string `json:"elementName"`
	// Attribute 是属性，指定要属性
	Attribute string `json:"attribute"`
	// Value 是值，指定要值
	Value string `json:"value"`
}

// ScreenshotInstruction 表示截图指令
// 包含截图所需的参数和选项
type ScreenshotInstruction struct {
	Instruction
	// ElementName 是元素名称
	ElementName string `json:"elementName,omitempty"`
	// Format 是格式，指定要格式
	Format string `json:"format,omitempty"`
	// Quality 是质量，指定要质量
	Quality int `json:"quality,omitempty"`
	// FullPage 是是否全屏，指定是否全屏
	FullPage bool `json:"fullPage,omitempty"`
}

// InstructionResult 表示指令执行的结果
// 包含执行是否成功、错误信息、执行时长和返回的数据
type InstructionResult struct {
	// TabID 是执行指令的标签页ID
	TabID int `json:"tabId"`
	// InstructionID 是被执行的指令ID
	InstructionID string `json:"instructionID"`
	// Success 表示指令是否执行成功，true表示成功，false表示失败
	Success bool `json:"success"`
	// Error 是错误信息，当执行失败时，包含详细的错误描述
	Error string `json:"error,omitempty"`
	// Duration 是指令执行的时长，单位为毫秒
	Duration int64 `json:"duration"`
	// Data 是指令执行后返回的数据，类型为any，可以包含任意类型的返回值
	Data any `json:"data,omitempty"`
}

// InstructionResults 表示某个标签页的所有指令执行结果列表
// 用于批量返回一个标签页上多个指令的执行结果
type InstructionResults struct {
	// TabID 是标签页ID，标识这些结果属于哪个标签页
	TabID int `json:"tabId"`
	// Results 是指令执行结果的列表，包含多个InstructionResult对象
	Results []InstructionResult `json:"results"`
}

// ParseInstruction 根据指令类型解析 json.RawMessage 为具体的指令类型
// 返回解析后的指令（基础 Instruction 结构）和错误信息
// rawData: 原始 JSON 数据
// 返回值: 基础指令结构和错误信息
func ParseInstruction(rawData json.RawMessage) (*Instruction, error) {
	var baseInst Instruction
	if err := json.Unmarshal(rawData, &baseInst); err != nil {
		return nil, fmt.Errorf("解析基础指令失败: %v", err)
	}
	return &baseInst, nil
}

// ParseInstructionToSpecific 根据指令类型解析 json.RawMessage 为具体的指令类型
// 返回解析后的具体指令类型（any 类型）和错误信息
// rawData: 原始 JSON 数据
// 返回值: 具体指令类型和错误信息
func ParseInstructionToSpecific(rawData json.RawMessage) (any, error) {
	// 先解析基础指令以获取 type 字段
	baseInst, err := ParseInstruction(rawData)

	if err != nil {
		return nil, err
	}

	// 根据 type 字段解析为具体类型
	switch baseInst.Type {
	case "navigate":
		var inst NavigateInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 NavigateInstruction 失败: %v", err)
		}
		return &inst, nil
	case "execute_script":
		var inst ExecuteScriptInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 ExecuteScriptInstruction 失败: %v", err)
		}
		return &inst, nil
	case "find_element":
		var inst FindElementInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 FindElementInstruction 失败: %v", err)
		}
		return &inst, nil
	case "input":
		var inst InputInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 InputInstruction 失败: %v", err)
		}
		return &inst, nil
	case "keyboard":
		var inst KeyboardInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 KeyboardInstruction 失败: %v", err)
		}
		return &inst, nil
	case "mouse":
		var inst MouseInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 MouseInstruction 失败: %v", err)
		}
		return &inst, nil
	case "get_attribute":
		var inst GetAttributeInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 GetAttributeInstruction 失败: %v", err)
		}
		return &inst, nil
	case "set_attribute":
		var inst SetAttributeInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 SetAttributeInstruction 失败: %v", err)
		}
		return &inst, nil
	case "screenshot":
		var inst ScreenshotInstruction
		if err := json.Unmarshal(rawData, &inst); err != nil {
			return nil, fmt.Errorf("解析 ScreenshotInstruction 失败: %v", err)
		}
		return &inst, nil
	default:
		// 未知类型，返回基础指令
		return baseInst, nil
	}
}
