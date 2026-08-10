package ai

import "encoding/json"

// Role 对话角色（与 OpenAI / Eino / LangChainGo 通用映射）。
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message 单条对话消息。
type Message struct {
	Role       Role   `json:"role"`
	Content    string `json:"content"`
	ToolCallID string `json:"toolCallId,omitempty"`
	Name       string `json:"name,omitempty"`
}

// ToolCall 模型请求调用的工具。
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ToolDefinition 注册给模型的工具描述。
type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

// ChatRequest 一次补全请求。
type ChatRequest struct {
	Messages    []Message
	Tools       []ToolDefinition
	Model       string
	Temperature *float64
	MaxTokens   *int
}

// ChatResponse 补全结果。
type ChatResponse struct {
	Message   Message
	ToolCalls []ToolCall
	Usage     Usage
	Raw       json.RawMessage `json:"-"`
}

// Usage token 用量（可选）。
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// StreamChunk 流式输出片段。
type StreamChunk struct {
	Delta   string
	Message Message
	Done    bool
	Err     error
}

// AgentRequest 多步 Agent 任务（ReAct 等由 Runner 实现）。
type AgentRequest struct {
	SystemPrompt string
	UserPrompt   string
	Tools        map[string]ToolHandler
	MaxSteps     int
	Model        string
}

// ToolHandler 工具执行函数；arguments 为 JSON 字符串。
type ToolHandler func(arguments string) (string, error)

// AgentResponse Agent 运行结果。
type AgentResponse struct {
	Answer   string
	Messages []Message
	Steps    int
}
