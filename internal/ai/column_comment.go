package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// ColumnCommentInput 待生成/翻译的字段。
type ColumnCommentInput struct {
	ColumnID      string `json:"columnId"`
	ColumnName    string `json:"columnName"`
	ColumnType    string `json:"columnType"`
	ColumnComment string `json:"columnComment"`
	JavaField     string `json:"javaField"`
}

// ColumnCommentItem 生成结果。
type ColumnCommentItem struct {
	ColumnID      string `json:"columnId"`
	ColumnComment string `json:"columnComment"`
}

// ColumnCommentMode comment=根据列名生成中文描述；translate=翻译已有描述。
type ColumnCommentMode string

const (
	ColumnCommentModeComment   ColumnCommentMode = "comment"
	ColumnCommentModeTranslate ColumnCommentMode = "translate"
)

// GenerateColumnComments 为选中字段批量生成注释或译文（模型由 DB + auto/fixed 解析）。
func (s *Service) GenerateColumnComments(ctx context.Context, rc ResolveContext, tableName, tableComment string, mode ColumnCommentMode, targetLang string, cols []ColumnCommentInput) ([]ColumnCommentItem, *ResolvedModel, error) {
	if len(cols) == 0 {
		return nil, nil, fmt.Errorf("请至少选择一个字段")
	}
	targetLang = normalizeLang(targetLang)
	system, user := buildColumnCommentPrompt(tableName, tableComment, mode, targetLang, cols)
	if rc.TaskRole == "" {
		rc.TaskRole = model.AIModelRoleFast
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
	items, err := parseColumnCommentItems(resp.Message.Content, cols)
	if err != nil {
		return nil, resolved, err
	}
	return items, resolved, nil
}

func normalizeLang(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	switch lang {
	case "en", "english", "英文":
		return "en"
	default:
		return "zh"
	}
}

func buildColumnCommentPrompt(tableName, tableComment string, mode ColumnCommentMode, targetLang string, cols []ColumnCommentInput) (string, string) {
	type colPayload struct {
		ColumnID      string `json:"columnId"`
		ColumnName    string `json:"columnName"`
		ColumnType    string `json:"columnType"`
		ColumnComment string `json:"columnComment,omitempty"`
		JavaField     string `json:"javaField,omitempty"`
	}
	payload := make([]colPayload, len(cols))
	for i, c := range cols {
		payload[i] = colPayload{
			ColumnID:      c.ColumnID,
			ColumnName:    c.ColumnName,
			ColumnType:    c.ColumnType,
			ColumnComment: c.ColumnComment,
			JavaField:     c.JavaField,
		}
	}
	b, _ := json.Marshal(payload)
	system := `你是数据库字段注释助手。严格只输出 JSON，不要 Markdown 代码块，不要额外说明。
输出格式：{"items":[{"columnId":"字符串","columnComment":"字符串"}]}`
	switch mode {
	case ColumnCommentModeTranslate:
		langLabel := "中文"
		if targetLang == "en" {
			langLabel = "英文"
		}
		system += fmt.Sprintf(`
任务：将字段描述翻译为%s；若原描述为空则根据列名、Java 属性推断业务含义后翻译。
comment 应简短（通常 2~12 字），适合作为代码生成器的 columnComment。`, langLabel)
	default:
		system += `
任务：根据表名、列名、物理类型、Java 属性生成简短中文业务描述（2~12 字），适合作为代码生成器 columnComment。`
	}
	user := fmt.Sprintf("表名: %s\n表说明: %s\n字段列表 JSON:\n%s", tableName, tableComment, string(b))
	return system, user
}

type columnCommentLLM struct {
	Items []ColumnCommentItem `json:"items"`
}

func parseColumnCommentItems(content string, cols []ColumnCommentInput) ([]ColumnCommentItem, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var parsed columnCommentLLM
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("解析 AI 响应失败: %w", err)
	}
	if len(parsed.Items) == 0 {
		return nil, fmt.Errorf("AI 未返回任何字段注释")
	}
	allowed := map[string]struct{}{}
	for _, c := range cols {
		allowed[c.ColumnID] = struct{}{}
	}
	out := make([]ColumnCommentItem, 0, len(parsed.Items))
	for _, item := range parsed.Items {
		if item.ColumnID == "" || item.ColumnComment == "" {
			continue
		}
		if _, ok := allowed[item.ColumnID]; !ok {
			continue
		}
		out = append(out, ColumnCommentItem{
			ColumnID:      item.ColumnID,
			ColumnComment: strings.TrimSpace(item.ColumnComment),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("AI 响应中无有效字段注释")
	}
	return out, nil
}
