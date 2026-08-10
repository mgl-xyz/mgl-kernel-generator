package openai_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
	"github.com/mgl-ee/mgl-kernel-generator/internal/ai/backends/openai"
)

func TestOpenAIChat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": "hello"}},
			},
			"usage": map[string]any{"prompt_tokens": 1, "completion_tokens": 2, "total_tokens": 3},
		})
	}))
	defer srv.Close()

	p, err := openai.New(ai.ProviderConfig{
		Model:   "test-model",
		BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.Chat(context.Background(), ai.ChatRequest{
		Model:    "test-model",
		Messages: []ai.Message{{Role: ai.RoleUser, Content: "ping"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message.Content != "hello" {
		t.Fatalf("content = %q", resp.Message.Content)
	}
	if resp.Usage.TotalTokens != 3 {
		t.Fatalf("tokens = %d", resp.Usage.TotalTokens)
	}
}
