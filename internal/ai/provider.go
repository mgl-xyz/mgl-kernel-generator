package ai

import (
	"context"
)

// Provider 底层 LLM 后端抽象（对齐 Spring AI ChatModel）。
type Provider interface {
	// Name 注册名，如 openai / eino / langchaingo。
	Name() string
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
	ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
	Close() error
}

// ProviderFactory 按配置创建 Provider。
type ProviderFactory func(cfg ProviderConfig) (Provider, error)

// ProviderConfig 创建 Provider 时的运行时参数（来自 SQLite 模型 + config 客户端）。
type ProviderConfig struct {
	Model       string
	BaseURL     string
	APIKey      string
	TimeoutSec  int
	Extra       map[string]string
}
