// Package entity 定义了指令相关的数据实体结构
// 包括指令本身的结构、指令执行结果的结构，以及结果列表的结构
package entity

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
	// Params 是指令的参数映射表，用于存储指令类型特定的参数
	// 不同的指令类型会有不同的参数结构，例如导航指令需要url参数，输入指令需要text参数等
	// 类型为map[string]any，可以灵活存储各种类型的参数值
	Params map[string]any `json:"params,omitempty" dc:"指令参数"`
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
