//go:build ai_eino

package eino

import (
	"context"
	"fmt"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
)

func init() {
	ai.Register("eino", New)
}

// Provider 将 internal/ai 请求转发到 CloudWeGo Eino ChatModel。
// 构建：go build -tags ai_eino
// 依赖：go get github.com/cloudwego/eino@latest github.com/cloudwego/eino-ext@latest
type Provider struct {
	model string
	// chatModel components.ChatModel  // 接入 Eino 后取消注释并注入
}

func New(cfg ai.ProviderConfig) (ai.Provider, error) {
	return &Provider{model: cfg.Model}, nil
}

func (p *Provider) Name() string { return "eino" }

func (p *Provider) Chat(_ context.Context, _ ai.ChatRequest) (*ai.ChatResponse, error) {
	return nil, fmt.Errorf("eino: wire github.com/cloudwego/eino ChatModel in backends/eino/provider.go")
}

func (p *Provider) ChatStream(_ context.Context, _ ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	return nil, ai.ErrNotSupported
}

func (p *Provider) Close() error { return nil }
