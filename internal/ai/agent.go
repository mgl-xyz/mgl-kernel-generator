package ai

import "context"

// AgentRunner 多步推理执行器（ReAct、Plan-Execute 等由不同实现提供）。
type AgentRunner interface {
	Run(ctx context.Context, req AgentRequest) (*AgentResponse, error)
}
