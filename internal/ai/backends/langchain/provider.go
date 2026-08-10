//go:build ai_langchain

package langchain

import (
	"context"
	"fmt"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
)

func init() {
	ai.Register("langchaingo", New)
	ai.Register("langchain", New)
}

// Provider 将 internal/ai 请求转发到 LangChainGo llms.Model。
// 构建：go build -tags ai_langchain
// 依赖：go get github.com/tmc/langchaingo@latest
type Provider struct {
	model string
}

func New(cfg ai.ProviderConfig) (ai.Provider, error) {
	return &Provider{model: cfg.Model}, nil
}

func (p *Provider) Name() string { return "langchaingo" }

func (p *Provider) Chat(_ context.Context, _ ai.ChatRequest) (*ai.ChatResponse, error) {
	return nil, fmt.Errorf("langchaingo: wire github.com/tmc/langchaingo llms.Model in backends/langchain/provider.go")
}

func (p *Provider) ChatStream(_ context.Context, _ ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	return nil, ai.ErrNotSupported
}

func (p *Provider) Close() error { return nil }
