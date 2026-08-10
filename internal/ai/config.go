package ai

import (
	"os"
	"strings"
)

// ConfigFromYAMLFields 从 config.AIConfig 映射。
func ConfigFromYAMLFields(enabled bool, impl, legacyClient, legacyBackend string, timeoutSec int) Config {
	v := strings.TrimSpace(impl)
	if v == "" {
		v = strings.TrimSpace(legacyClient)
	}
	if v == "" {
		v = strings.TrimSpace(legacyBackend)
	}
	v = strings.ToLower(v)
	switch v {
	case "eino", "langchaingo", "langchain":
		if v == "langchain" {
			v = "langchaingo"
		}
	case "", "openai", "anthropic", "openai_compat", "native", "direct", "http":
		v = ImplNative
	default:
		if v != "eino" && v != "langchaingo" {
			v = ImplNative
		}
	}
	if v == "" {
		v = ImplNative
	}
	return Config{Enabled: enabled, Impl: v, TimeoutSec: timeoutSec}
}

func ResolveEnvAPIKey() string {
	if k := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); k != "" {
		return k
	}
	return strings.TrimSpace(os.Getenv("AI_API_KEY"))
}
