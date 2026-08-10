package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// TestModel 发送最小 Chat 请求验证模型连通性（不依赖 ai.enabled）。
func (s *Service) TestModel(ctx context.Context, m model.AIModel) error {
	if strings.TrimSpace(m.ModelID) == "" {
		return fmt.Errorf("modelId 不能为空")
	}
	protocol := m.Protocol
	if protocol == "" {
		protocol = model.AIProtocolOpenAI
	}
	resolved := &ResolvedModel{
		Model:    m,
		Impl:     s.Impl(),
		Protocol: protocol,
	}
	p, err := s.newProviderForModel(resolved, 0)
	if err != nil {
		return err
	}
	defer p.Close()
	maxTok := 8
	_, err = p.Chat(ctx, ChatRequest{
		Model: m.ModelID,
		Messages: []Message{{
			Role:    RoleUser,
			Content: "Reply with exactly: ok",
		}},
		MaxTokens: &maxTok,
	})
	return err
}
