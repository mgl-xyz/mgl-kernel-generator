package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// Config 服务端 AI：实现方式（impl）+ 超时；请求格式（protocol）在每条模型上配置。
type Config struct {
	Enabled    bool
	Impl       string // native | eino | langchaingo
	TimeoutSec int
}

// ModelStore 模型与偏好持久化。
type ModelStore interface {
	ListAIModels(ctx context.Context) ([]model.AIModel, error)
	GetAIModel(ctx context.Context, id int64) (*model.AIModel, error)
	GetDefaultAIModel(ctx context.Context) (*model.AIModel, error)
	GetAIModelByRole(ctx context.Context, role string) (*model.AIModel, error)
	GetAIPreference(ctx context.Context) (*model.AIPreference, error)
	SaveAIPreference(ctx context.Context, pref *model.AIPreference) error
}

// Service 对外 AI 门面。
type Service struct {
	cfg   Config
	store ModelStore
}

func NewService(cfg Config, store ModelStore) (*Service, error) {
	if cfg.Impl == "" {
		cfg.Impl = ImplNative
	}
	return &Service{cfg: cfg, store: store}, nil
}

func (s *Service) Enabled() bool { return s.cfg.Enabled }

func (s *Service) Impl() string {
	if s.cfg.Impl == "" {
		return ImplNative
	}
	return normalizeBackend(s.cfg.Impl)
}

func (s *Service) Close() error { return nil }

type ResolveContext struct {
	TaskRole        string
	OverrideModelID *int64
	TimeoutSec      int // 0 表示使用 config；部分长任务可单独加大
}

type ResolvedModel struct {
	Model     model.AIModel
	Impl      string
	Protocol  string
	Selection string
}

func (s *Service) ResolveModel(ctx context.Context, rc ResolveContext) (*ResolvedModel, error) {
	if !s.Enabled() {
		return nil, fmt.Errorf("AI 未启用，请在 config.yaml 设置 ai.enabled=true")
	}
	if s.store == nil {
		return nil, fmt.Errorf("ai: model store not configured")
	}
	var picked *model.AIModel
	selection := model.AISelectionAuto

	if rc.OverrideModelID != nil {
		m, err := s.store.GetAIModel(ctx, *rc.OverrideModelID)
		if err != nil {
			return nil, err
		}
		if m == nil || !m.Enabled {
			return nil, fmt.Errorf("指定的模型不可用")
		}
		picked = m
		selection = "override"
	} else {
		pref, err := s.store.GetAIPreference(ctx)
		if err != nil {
			return nil, err
		}
		if pref.SelectionMode == model.AISelectionFixed {
			selection = model.AISelectionFixed
			if pref.FixedModelID == nil {
				return nil, fmt.Errorf("已选择指定模型但未配置 fixedModelId")
			}
			m, err := s.store.GetAIModel(ctx, *pref.FixedModelID)
			if err != nil {
				return nil, err
			}
			if m == nil || !m.Enabled {
				return nil, fmt.Errorf("指定的模型不可用或已禁用")
			}
			picked = m
		} else {
			if rc.TaskRole != "" {
				m, err := s.store.GetAIModelByRole(ctx, rc.TaskRole)
				if err != nil {
					return nil, err
				}
				if m != nil {
					picked = m
				}
			}
			if picked == nil {
				m, err := s.store.GetDefaultAIModel(ctx)
				if err != nil {
					return nil, err
				}
				picked = m
			}
		}
	}
	if picked == nil {
		return nil, fmt.Errorf("未配置可用模型，请在「AI 模型」页面添加并启用")
	}
	protocol := picked.Protocol
	if protocol == "" {
		protocol = model.AIProtocolOpenAI
	}
	return &ResolvedModel{
		Model:     *picked,
		Impl:      s.Impl(),
		Protocol:  protocol,
		Selection: selection,
	}, nil
}

func (s *Service) Chat(ctx context.Context, rc ResolveContext, req ChatRequest) (*ChatResponse, error) {
	_, resp, err := s.chatResolved(ctx, rc, req)
	return resp, err
}

func (s *Service) chatResolved(ctx context.Context, rc ResolveContext, req ChatRequest) (*ResolvedModel, *ChatResponse, error) {
	resolved, err := s.ResolveModel(ctx, rc)
	if err != nil {
		return nil, nil, err
	}
	p, err := s.newProviderForModel(resolved, rc.TimeoutSec)
	if err != nil {
		return nil, nil, err
	}
	defer p.Close()
	req.Model = resolved.Model.ModelID
	resp, err := p.Chat(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	return resolved, resp, nil
}

// newProviderForModel：impl=native 时按 model.protocol 选 HTTP 客户端；impl=eino/langchaingo 走框架适配。
func (s *Service) newProviderForModel(resolved *ResolvedModel, timeoutOverride int) (Provider, error) {
	key := strings.TrimSpace(resolved.Model.APIKey)
	if key == "" {
		key = ResolveEnvAPIKey()
	}
	timeoutSec := s.cfg.TimeoutSec
	if timeoutOverride > 0 {
		timeoutSec = timeoutOverride
	}
	cfg := ProviderConfig{
		Model:      resolved.Model.ModelID,
		BaseURL:    resolved.Model.BaseURL,
		APIKey:     key,
		TimeoutSec: timeoutSec,
	}
	impl := normalizeBackend(resolved.Impl)
	switch impl {
	case "eino", "langchaingo", "langchain":
		if impl == "langchain" {
			impl = "langchaingo"
		}
		return NewProvider(impl, cfg)
	default:
		protocol := normalizeBackend(resolved.Protocol)
		if protocol == "" {
			protocol = model.AIProtocolOpenAI
		}
		return NewProvider(protocol, cfg)
	}
}

func (s *Service) ListModels(ctx context.Context) ([]model.AIModel, error) {
	if s.store == nil {
		return nil, nil
	}
	return s.store.ListAIModels(ctx)
}

func (s *Service) GetPreference(ctx context.Context) (*model.AIPreference, error) {
	if s.store == nil {
		return &model.AIPreference{SelectionMode: model.AISelectionAuto}, nil
	}
	return s.store.GetAIPreference(ctx)
}

func (s *Service) SavePreference(ctx context.Context, pref *model.AIPreference) error {
	if s.store == nil {
		return fmt.Errorf("ai: model store not configured")
	}
	return s.store.SaveAIPreference(ctx, pref)
}

type Status struct {
	Enabled         bool                `json:"enabled"`
	Ready           bool                `json:"ready"`
	Impl            string              `json:"impl"`
	ImplLabel       string              `json:"implLabel"`
	Implementations   []Option            `json:"implementations"`
	Protocols       []Option            `json:"protocols"`
	Preference      *model.AIPreference `json:"preference,omitempty"`
	Models          []model.AIModel     `json:"models"`
	Resolved        *ResolvedSummary    `json:"resolved,omitempty"`
}

type ResolvedSummary struct {
	ModelID       string `json:"modelId"`
	ModelName     string `json:"modelName"`
	Protocol      string `json:"protocol"`
	ProtocolLabel string `json:"protocolLabel"`
	Selection     string `json:"selection"`
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	st := Status{
		Enabled:         s.Enabled(),
		Impl:            s.Impl(),
		ImplLabel:       ImplLabel(s.Impl()),
		Implementations: ListImplOptions(s.Impl()),
		Protocols:       ListProtocolOptions(),
	}
	if s.store == nil {
		return st, nil
	}
	pref, err := s.store.GetAIPreference(ctx)
	if err != nil {
		return st, err
	}
	st.Preference = pref
	models, err := s.store.ListAIModels(ctx)
	if err != nil {
		return st, err
	}
	st.Models = models
	if s.Enabled() {
		if resolved, err := s.ResolveModel(ctx, ResolveContext{TaskRole: model.AIModelRoleFast}); err == nil {
			st.Ready = true
			st.Resolved = &ResolvedSummary{
				ModelID:       resolved.Model.ModelID,
				ModelName:     resolved.Model.Name,
				Protocol:      resolved.Protocol,
				ProtocolLabel: ProtocolLabel(resolved.Protocol),
				Selection:     resolved.Selection,
			}
		}
	}
	return st, nil
}

// Client 兼容旧调用。
func (s *Service) Client() string { return s.Impl() }
