package noop

import (
	"context"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
)

func init() {
	ai.Register("noop", New)
}

type Provider struct{}

func New(_ ai.ProviderConfig) (ai.Provider, error) {
	return &Provider{}, nil
}

func (p *Provider) Name() string { return "noop" }

func (p *Provider) Chat(_ context.Context, _ ai.ChatRequest) (*ai.ChatResponse, error) {
	return nil, ai.ErrNotSupported
}

func (p *Provider) ChatStream(_ context.Context, _ ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	return nil, ai.ErrNotSupported
}

func (p *Provider) Close() error { return nil }
