package config

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 全局配置（HTTP 服务）。
type Config struct {
	Author        string `yaml:"author"`
	PackageName   string `yaml:"packageName"`
	AutoRemovePre bool   `yaml:"autoRemovePre"`
	TablePrefix   string `yaml:"tablePrefix"`

	Server ServerConfig `yaml:"server"`
	Store  StoreConfig  `yaml:"store"`
	AI     AIConfig     `yaml:"ai"`
}

// AIConfig 实现方式与开关（模型与请求格式 protocol 存 SQLite）。
type AIConfig struct {
	Enabled    bool   `yaml:"enabled"`
	Impl       string `yaml:"impl"`    // native | eino | langchaingo
	Client     string `yaml:"client"`  // 已废弃，见 ImplName()
	Backend    string `yaml:"backend"` // 已废弃，见 ImplName()
	TimeoutSec int    `yaml:"timeoutSec"`
}

// ImplName 返回实现方式；旧配置 ai.client=openai/anthropic 视为 native。
func (c *AIConfig) ImplName() string {
	if v := strings.TrimSpace(c.Impl); v != "" {
		return normalizeAIImpl(v)
	}
	legacy := strings.TrimSpace(c.Client)
	if legacy == "" {
		legacy = strings.TrimSpace(c.Backend)
	}
	return normalizeAIImpl(legacy)
}

func normalizeAIImpl(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "eino", "langchaingo", "langchain":
		if v == "langchain" {
			return "langchaingo"
		}
		return v
	case "", "native", "direct", "http", "openai", "anthropic", "openai_compat":
		return "native"
	default:
		return v
	}
}

type ServerConfig struct {
	Addr   string `yaml:"addr"`
	APIKey string `yaml:"apiKey"` // 可选；非空时要求 Header X-API-Key
}

type StoreConfig struct {
	SQLitePath string `yaml:"sqlitePath"`
}

func Default() *Config {
	home, _ := os.UserConfigDir()
	dbPath := filepath.Join(home, "mgl-kernel-generator", "generator.db")
	return &Config{
		Author:        "",
		PackageName:   "pub.mgl.system",
		AutoRemovePre: false,
		TablePrefix:   "sys_",
		Server: ServerConfig{
			Addr: ":8090",
		},
		Store: StoreConfig{
			SQLitePath: dbPath,
		},
		AI: AIConfig{
			Enabled:    false,
			Impl:       "native",
			TimeoutSec: 300,
		},
	}
}

func DefaultConfigPath() string {
	home, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "mgl-kernel-generator", "config.yaml")
}

func Load(path string) (*Config, error) {
	if path == "" {
		path = DefaultConfigPath()
	}
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	if strings.HasPrefix(cfg.Store.SQLitePath, "~/") {
		home, _ := os.UserHomeDir()
		cfg.Store.SQLitePath = filepath.Join(home, cfg.Store.SQLitePath[2:])
	}
	return cfg, nil
}

func (c *Config) ApplyGenDefaults() {
	GenAuthor = c.Author
	GenPackageName = c.PackageName
	GenAutoRemovePre = c.AutoRemovePre
	GenTablePrefix = c.TablePrefix
}

// 运行时生成默认值（GenUtils 对齐 generator.yml）。
var (
	GenAuthor        = ""
	GenPackageName   = "pub.mgl.system"
	GenAutoRemovePre = false
	GenTablePrefix   = "sys_"
)
