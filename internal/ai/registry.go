package ai

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

var (
	registryMu sync.RWMutex
	registry   = map[string]ProviderFactory{}
)

// Register 注册后端工厂；通常在 backends/*/init 中调用。
func Register(name string, factory ProviderFactory) {
	registryMu.Lock()
	defer registryMu.Unlock()
	name = normalizeBackend(name)
	if name == "" || factory == nil {
		panic("ai: invalid Register")
	}
	registry[name] = factory
}

// NewProvider 按名称创建 Provider。
func NewProvider(name string, cfg ProviderConfig) (Provider, error) {
	registryMu.RLock()
	factory, ok := registry[normalizeBackend(name)]
	registryMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("ai: unknown backend %q (available: %s)", name, strings.Join(ListBackends(), ", "))
	}
	return factory(cfg)
}

// ListBackends 返回已注册后端名（排序）。
func ListBackends() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]string, 0, len(registry))
	for name := range registry {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func normalizeBackend(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
