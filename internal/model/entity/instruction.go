// Package entity 定义了指令相关的数据实体结构
// 包括指令本身的结构、指令执行结果的结构，以及结果列表的结构
package entity

// Instruction 表示一个待执行的指令实体
//
// 业务逻辑：封装浏览器自动化操作指令，用于在指定的浏览器标签页上执行各种操作（点击、输入、导航等），
// 支持指令级别的执行控制（延迟、重试、超时、错误处理），实现灵活的浏览器自动化流程编排。
//
// 实现方式：使用结构体定义指令标识、目标标签页、指令类型、执行参数和指令参数，
// 通过JSON序列化传输，Params字段使用map[string]any类型支持不同指令类型的灵活参数结构。
//
// 注意事项：
//   - InstructionID必须全局唯一，用于跟踪和匹配指令执行结果
//   - TabID必须指向存在的标签页，否则指令执行会失败
//   - Type字段决定指令类型，不同的指令类型需要不同的Params参数结构
//   - Delay单位为毫秒，用于在执行前等待，避免页面加载未完成的问题
//   - Retry次数不包括首次执行，设置为0表示不重试
//   - Timeout单位为毫秒，超时后指令会被标记为失败
//   - IgnoreError为true时，即使执行失败也不会中断后续指令的执行
//   - Params字段根据指令类型不同而不同，需要参考具体指令类型的文档
//
// 相关代码：
//   - internal/logic/instruction/instruction.go - Instruction() 函数发送指令列表
//   - internal/websocket/server.go - handleInstructionsMessage() 函数处理指令执行结果
//   - internal/manager/instruction_result_manager.go - 管理指令执行结果的存储和查询
type Instruction struct {
	// InstructionID 是指令的唯一标识符，用于跟踪和识别指令
	InstructionID string `json:"instructionID"`
	// TabID 是目标标签页的ID，指定指令在哪个标签页上执行
	TabID int `json:"tabId"`
	// Type 是指令的类型，用于区分不同类型的操作（如点击、输入、导航等）
	Type string `json:"type"`
	// Delay 是执行前的延迟时间，单位为毫秒，用于等待页面加载或元素出现
	Delay int `json:"delay,omitempty"`
	// Retry 是重试次数，当指令执行失败时，可以重试的次数（不包括首次执行）
	Retry int `json:"retry,omitempty"`
	// Timeout 是超时时间，单位为毫秒，如果指令在指定时间内未完成，将被视为超时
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
//
// 业务逻辑：封装单个指令的执行结果，用于从浏览器节点返回指令执行状态、错误信息和返回数据，
// 支持指令执行性能监控（通过Duration字段），实现指令执行的可追溯性和错误诊断。
//
// 实现方式：使用结构体定义标签页ID、指令ID、成功标志、错误信息、执行时长和返回数据，
// 通过JSON序列化传输，Error和Data字段使用omitempty标签，Duration单位为毫秒。
//
// 注意事项：
//   - InstructionID必须与对应的Instruction.InstructionID匹配，用于关联指令和结果
//   - TabID必须与对应的Instruction.TabID匹配，用于标识执行指令的标签页
//   - Success为false时，Error字段通常包含详细的错误描述
//   - Duration字段包含指令执行的总时长（包括延迟和重试时间）
//   - Data字段类型为any，根据不同的指令类型返回不同的数据格式
//   - 结果通过InstructionResultManager管理，支持批量结果查询
//
// 相关代码：
//   - internal/manager/instruction_result_manager.go - AddResult() 和 WaitResults() 函数管理结果
//   - internal/logic/instruction/instruction.go - Instruction() 函数等待并返回指令执行结果
//   - internal/websocket/server.go - handleInstructionsMessage() 函数接收并存储指令执行结果
type InstructionResult struct {
	// TabID 是执行指令的标签页ID
	TabID int `json:"tabId"`
	// InstructionID 是被执行的指令ID
	InstructionID string `json:"instructionID"`
	// Success 表示指令是否执行成功，true表示成功，false表示失败
	Success bool `json:"success"`
	// Error 是错误信息，当执行失败时，包含详细的错误描述
	Error string `json:"error,omitempty"`
	// Duration 是指令执行的时长，单位为毫秒，包括延迟和重试时间
	Duration int64 `json:"duration"`
	// Data 是指令执行后返回的数据，类型为any，可以包含任意类型的返回值
	Data any `json:"data,omitempty"`
}

// InstructionResults 表示某个标签页的所有指令执行结果列表
//
// 业务逻辑：封装批量指令的执行结果，用于一次性返回一个标签页上多个指令的执行结果，
// 支持批量指令执行的统一管理和结果汇总，提高指令执行结果的查询效率。
//
// 实现方式：使用结构体定义标签页ID和结果列表，通过JSON序列化传输，
// Results字段包含多个InstructionResult对象，按照指令执行顺序排列。
//
// 注意事项：
//   - TabID必须与所有InstructionResult中的TabID一致，标识这些结果属于哪个标签页
//   - Results数组可能为空，表示该标签页上没有指令执行结果
//   - Results数组中的结果顺序可能与指令发送顺序不同，需要根据InstructionID匹配
//   - 所有结果都属于同一个标签页，不同标签页的结果需要分别返回
//
// 相关代码：
//   - internal/manager/instruction_result_manager.go - WaitResults() 函数返回InstructionResults
//   - internal/logic/instruction/instruction.go - Instruction() 函数接收InstructionResults
//   - internal/websocket/server.go - handleInstructionsMessage() 函数构建InstructionResults
type InstructionResults struct {
	// TabID 是标签页ID，标识这些结果属于哪个标签页
	TabID int `json:"tabId"`
	// Results 是指令执行结果的列表，包含多个InstructionResult对象
	Results []InstructionResult `json:"results"`
}
