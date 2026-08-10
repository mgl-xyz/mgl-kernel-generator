package ai

import "fmt"

// Option 下拉/说明项（实现方式或请求格式）。
type Option struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Available   bool   `json:"available"`
	Hint        string `json:"hint,omitempty"`
	BuildTag    string `json:"buildTag,omitempty"`
}

// BackendOption 兼容旧 JSON 字段名。
type BackendOption = Option

func probeProvider(name string) bool {
	_, err := NewProvider(name, ProviderConfig{Model: "probe"})
	return err == nil
}

var ErrNotSupported = fmt.Errorf("ai: operation not supported by provider")

// ImplNative 内置 HTTP 客户端（按模型 protocol 选择 openai/anthropic 格式）。
const ImplNative = "native"

var catalogImpls = []Option{
	{Value: ImplNative, Label: "内置 HTTP（native）", Description: "标准库实现；具体请求格式由每条模型的 protocol 决定"},
	{Value: "eino", Label: "CloudWeGo Eino", Description: "Eino 框架驱动 LLM 调用", BuildTag: "ai_eino", Hint: "go build -tags ai_eino"},
	{Value: "langchaingo", Label: "LangChainGo", Description: "LangChainGo 框架驱动 LLM 调用", BuildTag: "ai_langchain", Hint: "go build -tags ai_langchain"},
}

var catalogProtocols = []Option{
	{Value: "openai", Label: "OpenAI 协议", Description: "Chat Completions；兼容 OpenAI / Ollama / DeepSeek / vLLM"},
	{Value: "anthropic", Label: "Anthropic 协议", Description: "Messages API；Claude 等"},
}

func ListImplOptions(activeImpl string) []Option {
	active := normalizeBackend(activeImpl)
	out := make([]Option, 0, len(catalogImpls))
	for _, item := range catalogImpls {
		item.Available = implAvailable(item.Value)
		if item.Value == active {
			item.Description = "（config.yaml ai.impl）" + item.Description
		}
		out = append(out, item)
	}
	return out
}

func ListProtocolOptions() []Option {
	out := make([]Option, 0, len(catalogProtocols))
	for _, item := range catalogProtocols {
		item.Available = probeProvider(item.Value)
		out = append(out, item)
	}
	return out
}

func implAvailable(name string) bool {
	switch normalizeBackend(name) {
	case ImplNative, "", "direct", "http":
		return probeProvider("openai") || probeProvider("anthropic")
	case "eino", "langchaingo", "langchain":
		return probeProvider(name)
	default:
		return probeProvider(name)
	}
}

func ImplLabel(impl string) string {
	for _, o := range catalogImpls {
		if o.Value == normalizeBackend(impl) {
			return o.Label
		}
	}
	if normalizeBackend(impl) == ImplNative || impl == "" {
		return "内置 HTTP（native）"
	}
	return impl
}

func ProtocolLabel(protocol string) string {
	for _, o := range catalogProtocols {
		if o.Value == normalizeBackend(protocol) {
			return o.Label
		}
	}
	return protocol
}

func ListBackendOptions() []Option { return ListImplOptions("") }

func ListClientOptions(active string) []Option { return ListImplOptions(active) }

func ClientLabel(client string) string { return ImplLabel(client) }
