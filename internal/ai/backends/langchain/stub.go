//go:build !ai_langchain

package langchain

import (
	"fmt"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
)

func init() {
	ai.Register("langchaingo", New)
	ai.Register("langchain", New)
}

func New(_ ai.ProviderConfig) (ai.Provider, error) {
	return nil, fmt.Errorf("langchaingo backend not compiled: rebuild with -tags ai_langchain and add github.com/tmc/langchaingo")
}
