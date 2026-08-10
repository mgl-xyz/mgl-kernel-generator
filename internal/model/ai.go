package model

import "time"

// AIModel 模型配置（凭证 + 请求格式 protocol；实现方式由 config.yaml ai.impl 指定）。
type AIModel struct {
	ID         int64      `json:"id,string"`
	Name       string     `json:"name"`
	ModelID    string     `json:"modelId"`
	Protocol   string     `json:"protocol"` // openai | anthropic
	BaseURL    string     `json:"baseUrl"`
	APIKey    string     `json:"apiKey"`
	Role      string     `json:"role"` // general | fast | reasoning，auto 模式下按任务选用
	Enabled   bool       `json:"enabled"`
	IsDefault bool       `json:"isDefault"`
	SortOrder int        `json:"sortOrder"`
	Remark    string     `json:"remark"`
	CreateTime *time.Time `json:"createTime,omitempty"`
	UpdateTime *time.Time `json:"updateTime,omitempty"`
}

// AIPreference 全局模型选择策略（类似 Cursor：auto / 指定模型）。
type AIPreference struct {
	SelectionMode string `json:"selectionMode"` // auto | fixed
	FixedModelID  *int64 `json:"fixedModelId,string,omitempty"`
	UpdateTime    *time.Time `json:"updateTime,omitempty"`
}

const (
	AISelectionAuto  = "auto"
	AISelectionFixed = "fixed"

	AIModelRoleGeneral   = "general"
	AIModelRoleFast      = "fast"
	AIModelRoleReasoning = "reasoning"

	AIProtocolOpenAI     = "openai"
	AIProtocolAnthropic  = "anthropic"
)
