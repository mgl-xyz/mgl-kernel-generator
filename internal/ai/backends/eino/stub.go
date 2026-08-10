//go:build !ai_eino

package eino

import (
	"fmt"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
)

func init() {
	ai.Register("eino", New)
}

func New(_ ai.ProviderConfig) (ai.Provider, error) {
	return nil, fmt.Errorf("eino backend not compiled: rebuild with -tags ai_eino and add github.com/cloudwego/eino")
}
