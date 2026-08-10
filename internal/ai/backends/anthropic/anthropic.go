package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
)

const defaultBaseURL = "https://api.anthropic.com/v1"
const apiVersion = "2023-06-01"

func init() {
	ai.Register("anthropic", New)
}

type Provider struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func New(cfg ai.ProviderConfig) (ai.Provider, error) {
	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	timeout := 60 * time.Second
	if cfg.TimeoutSec > 0 {
		timeout = time.Duration(cfg.TimeoutSec) * time.Second
	}
	return &Provider{
		baseURL: baseURL,
		apiKey:  cfg.APIKey,
		httpClient: &http.Client{Timeout: timeout},
	}, nil
}

func (p *Provider) Name() string { return "anthropic" }
func (p *Provider) Close() error { return nil }

func (p *Provider) ChatStream(_ context.Context, _ ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	return nil, ai.ErrNotSupported
}

type messagesPayload struct {
	Model     string           `json:"model"`
	MaxTokens int              `json:"max_tokens"`
	System    string           `json:"system,omitempty"`
	Messages  []messagePayload `json:"messages"`
}

type messagePayload struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type messagesResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func (p *Provider) Chat(ctx context.Context, req ai.ChatRequest) (*ai.ChatResponse, error) {
	model := strings.TrimSpace(req.Model)
	if model == "" {
		return nil, fmt.Errorf("anthropic: model is required")
	}
	var system strings.Builder
	var messages []messagePayload
	for _, m := range req.Messages {
		switch m.Role {
		case ai.RoleSystem:
			if system.Len() > 0 {
				system.WriteByte('\n')
			}
			system.WriteString(m.Content)
		case ai.RoleUser, ai.RoleAssistant:
			role := string(m.Role)
			if m.Role == ai.RoleAssistant {
				role = "assistant"
			}
			messages = append(messages, messagePayload{Role: role, Content: m.Content})
		case ai.RoleTool:
			messages = append(messages, messagePayload{Role: "user", Content: m.Content})
		}
	}
	if len(messages) == 0 {
		return nil, fmt.Errorf("anthropic: messages required")
	}
	payload := messagesPayload{
		Model:     model,
		MaxTokens: 4096,
		System:    system.String(),
		Messages:  messages,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/messages", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", apiVersion)
	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("anthropic: http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed messagesResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	var content strings.Builder
	for _, block := range parsed.Content {
		if block.Type == "text" {
			content.WriteString(block.Text)
		}
	}
	return &ai.ChatResponse{
		Message: ai.Message{Role: ai.RoleAssistant, Content: content.String()},
		Usage: ai.Usage{
			PromptTokens:     parsed.Usage.InputTokens,
			CompletionTokens: parsed.Usage.OutputTokens,
			TotalTokens:      parsed.Usage.InputTokens + parsed.Usage.OutputTokens,
		},
		Raw: json.RawMessage(raw),
	}, nil
}
