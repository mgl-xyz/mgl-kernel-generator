package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// TemplateImportPlanInput 分步计划请求。
type TemplateImportPlanInput struct {
	PartKey     string `json:"partKey"`
	TplCategory string `json:"tplCategory"`
	SQLDBKind   string `json:"sqlDbKind"`
	SourceCode  string `json:"sourceCode"`
}

// TemplateImportPlanResult 分步计划结果。
type TemplateImportPlanResult struct {
	Mode        string          `json:"mode"` // single | staged
	PartKey     string          `json:"partKey"`
	FilePath    string          `json:"filePath"`
	TplCategory string          `json:"tplCategory"`
	SQLDBKind   string          `json:"sqlDbKind"`
	TotalChars  int             `json:"totalChars"`
	Chunks      []TemplateChunk `json:"chunks"`
}

// TemplateImportStepInput 单步转换请求。
type TemplateImportStepInput struct {
	PartKey            string `json:"partKey"`
	TplCategory        string `json:"tplCategory"`
	SQLDBKind          string `json:"sqlDbKind"`
	Hint               string `json:"hint"`
	ChunkIndex         int    `json:"chunkIndex"`
	ChunkTitle         string `json:"chunkTitle"`
	ChunkSource        string `json:"chunkSource"`
	TotalChunks        int    `json:"totalChunks"`
	AccumulatedContent string `json:"accumulatedContent"`
}

// TemplateImportStepResult 单步转换结果。
type TemplateImportStepResult struct {
	PartKey            string `json:"partKey"`
	FilePath           string `json:"filePath"`
	Fragment           string `json:"fragment"`
	AccumulatedContent string `json:"accumulatedContent"`
	Explanation        string `json:"explanation,omitempty"`
	ChunkIndex         int    `json:"chunkIndex"`
	TotalChunks        int    `json:"totalChunks"`
	Done               bool   `json:"done"`
}

// PlanTemplateImportAI 分析源码并返回分步计划（无 AI 调用）。
func (s *Service) PlanTemplateImportAI(_ context.Context, in TemplateImportPlanInput) (*TemplateImportPlanResult, error) {
	source := strings.TrimSpace(in.SourceCode)
	if source == "" {
		return nil, fmt.Errorf("请粘贴待转换的源码")
	}
	partKey := strings.TrimSpace(in.PartKey)
	if partKey == "" {
		partKey = inferPartKeyFromCode(source)
	}
	tplCategory := strings.TrimSpace(in.TplCategory)
	if tplCategory == "" {
		tplCategory = model.TplCRUD
	}
	sqlDBKind := strings.TrimSpace(in.SQLDBKind)
	if sqlDBKind == "" {
		sqlDBKind = "mysql"
	}
	filePath := defaultFilePath(partKey, tplCategory, sqlDBKind)
	if filePath == "" {
		return nil, fmt.Errorf("无法识别模板类型 partKey=%s", partKey)
	}
	chunks, mode := PlanTemplateImport(source, partKey)
	return &TemplateImportPlanResult{
		Mode:        mode,
		PartKey:     partKey,
		FilePath:    filePath,
		TplCategory: tplCategory,
		SQLDBKind:   sqlDBKind,
		TotalChars:  len(source),
		Chunks:      chunks,
	}, nil
}

// ImportTemplateStep 转换单个片段并拼接到累计模板。
func (s *Service) ImportTemplateStep(ctx context.Context, rc ResolveContext, in TemplateImportStepInput) (*TemplateImportStepResult, *ResolvedModel, error) {
	chunk := strings.TrimSpace(in.ChunkSource)
	if chunk == "" {
		return nil, nil, fmt.Errorf("片段内容为空")
	}
	partKey := strings.TrimSpace(in.PartKey)
	tplCategory := strings.TrimSpace(in.TplCategory)
	if tplCategory == "" {
		tplCategory = model.TplCRUD
	}
	sqlDBKind := strings.TrimSpace(in.SQLDBKind)
	if sqlDBKind == "" {
		sqlDBKind = "mysql"
	}
	filePath := defaultFilePath(partKey, tplCategory, sqlDBKind)

	system, user := buildTemplateImportStepPrompt(partKey, filePath, tplCategory, in.Hint, in.ChunkTitle, in.ChunkIndex, in.TotalChunks, in.AccumulatedContent, chunk)
	if rc.TaskRole == "" {
		rc.TaskRole = model.AIModelRoleGeneral
	}
	if rc.TimeoutSec == 0 {
		rc.TimeoutSec = s.cfg.TimeoutSec
	}
	if rc.TimeoutSec < 120 {
		rc.TimeoutSec = 120
	}

	resolved, resp, err := s.chatResolved(ctx, rc, ChatRequest{
		Messages: []Message{
			{Role: RoleSystem, Content: system},
			{Role: RoleUser, Content: user},
		},
	})
	if err != nil {
		return nil, nil, err
	}
	fragment, explanation, err := parseTemplateImportFragment(resp.Message.Content)
	if err != nil {
		return nil, resolved, err
	}
	accumulated := mergeTemplateFragments(in.AccumulatedContent, fragment)
	total := in.TotalChunks
	if total <= 0 {
		total = 1
	}
	done := in.ChunkIndex >= total-1
	return &TemplateImportStepResult{
		PartKey:            partKey,
		FilePath:           filePath,
		Fragment:           fragment,
		AccumulatedContent: accumulated,
		Explanation:        explanation,
		ChunkIndex:         in.ChunkIndex,
		TotalChunks:        total,
		Done:               done,
	}, resolved, nil
}

func buildTemplateImportStepPrompt(partKey, filePath, tplCategory, hint, chunkTitle string, chunkIndex, totalChunks int, accumulated, chunk string) (string, string) {
	system := `你是 mgl-kernel 代码生成器模板专家。当前为「分步转换」：只处理本片段源码，转为 Go text/template 片段。

严格要求：
1. 只输出 JSON，不要 Markdown 代码块。
2. JSON 格式：{"fragment":"本片段模板文本","explanation":"简短说明"}
3. fragment 仅包含本片段对应模板，不要重复已转换部分。
4. 使用 {{.ClassName}}、{{range .Columns}}、{{if crud .Table}} 等 Go template 语法。
5. 将具体类名/表名/包路径替换为模板变量；保留 mgl-kernel 框架注解。
6. 保持缩进，便于与前后片段拼接。`

	user := fmt.Sprintf("目标 partKey: %s\nfilePath: %s\ntplCategory: %s\n当前步骤: %d/%d · %s\n",
		partKey, filePath, tplCategory, chunkIndex+1, totalChunks, chunkTitle)
	if strings.TrimSpace(hint) != "" {
		user += "用户说明: " + strings.TrimSpace(hint) + "\n"
	}
	if strings.TrimSpace(accumulated) != "" {
		user += "\n已转换前缀（勿重复输出，仅作衔接参考）:\n" + trimForPrompt(accumulated, 1200) + "\n"
	}
	user += "\n本片段源码:\n" + chunk
	return system, user
}

func trimForPrompt(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n... (已截断)"
}

type templateImportFragmentLLM struct {
	Fragment    string `json:"fragment"`
	Explanation string `json:"explanation"`
}

func parseTemplateImportFragment(content string) (fragment, explanation string, err error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var parsed templateImportFragmentLLM
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return "", "", fmt.Errorf("解析 AI 响应失败: %w", err)
	}
	fragment = strings.TrimSpace(parsed.Fragment)
	if fragment == "" {
		return "", "", fmt.Errorf("AI 未返回片段内容")
	}
	return fragment, strings.TrimSpace(parsed.Explanation), nil
}

func mergeTemplateFragments(accumulated, fragment string) string {
	accumulated = strings.TrimRight(accumulated, " \t\r\n")
	fragment = strings.TrimLeft(fragment, " \t\r\n")
	if accumulated == "" {
		return fragment
	}
	if fragment == "" {
		return accumulated
	}
	return accumulated + "\n" + fragment
}
