package ai

import (
	"context"
	"encoding/json"
	"fmt"
)

// ReActAgent 基于 Chat + Tool Calling 的简单 Agent 循环。
type ReActAgent struct {
	provider Provider
}

func NewReActAgent(p Provider) *ReActAgent {
	return &ReActAgent{provider: p}
}

func (a *ReActAgent) Run(ctx context.Context, req AgentRequest) (*AgentResponse, error) {
	if a.provider == nil {
		return nil, fmt.Errorf("ai: react agent requires provider")
	}
	msgs := []Message{}
	if req.SystemPrompt != "" {
		msgs = append(msgs, Message{Role: RoleSystem, Content: req.SystemPrompt})
	}
	msgs = append(msgs, Message{Role: RoleUser, Content: req.UserPrompt})

	tools := make([]ToolDefinition, 0, len(req.Tools))
	for name, handler := range req.Tools {
		_ = handler
		tools = append(tools, ToolDefinition{
			Name:        name,
			Description: name,
			Parameters:  json.RawMessage(`{"type":"object","properties":{}}`),
		})
	}

	steps := 0
	for steps < req.MaxSteps {
		steps++
		resp, err := a.provider.Chat(ctx, ChatRequest{
			Messages: msgs,
			Tools:    tools,
			Model:    req.Model,
		})
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, resp.Message)
		if len(resp.ToolCalls) == 0 {
			return &AgentResponse{
				Answer:   resp.Message.Content,
				Messages: msgs,
				Steps:    steps,
			}, nil
		}
		for _, call := range resp.ToolCalls {
			handler, ok := req.Tools[call.Name]
			if !ok {
				return nil, fmt.Errorf("ai: unknown tool %q", call.Name)
			}
			out, err := handler(call.Arguments)
			if err != nil {
				return nil, fmt.Errorf("ai: tool %q: %w", call.Name, err)
			}
			msgs = append(msgs, Message{
				Role:       RoleTool,
				Content:    out,
				ToolCallID: call.ID,
				Name:       call.Name,
			})
		}
	}
	return nil, fmt.Errorf("ai: agent exceeded max steps (%d)", req.MaxSteps)
}
