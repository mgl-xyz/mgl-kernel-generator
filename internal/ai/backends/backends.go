// Package backends 通过 blank import 注册全部 AI 后端。
package backends

import (
	_ "github.com/mgl-ee/mgl-kernel-generator/internal/ai/backends/anthropic"
	_ "github.com/mgl-ee/mgl-kernel-generator/internal/ai/backends/eino"
	_ "github.com/mgl-ee/mgl-kernel-generator/internal/ai/backends/langchain"
	_ "github.com/mgl-ee/mgl-kernel-generator/internal/ai/backends/noop"
	_ "github.com/mgl-ee/mgl-kernel-generator/internal/ai/backends/openai"
)
