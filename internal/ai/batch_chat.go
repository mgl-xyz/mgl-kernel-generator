package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// BatchChatMessage 对话历史条目。
type BatchChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// BatchTableContext 传给模型的表摘要。
type BatchTableContext struct {
	TableID        string              `json:"tableId"`
	TableName      string              `json:"tableName"`
	TableComment   string              `json:"tableComment"`
	ClassName      string              `json:"className"`
	PackageName    string              `json:"packageName"`
	ModuleName     string              `json:"moduleName"`
	BusinessName   string              `json:"businessName"`
	FunctionName   string              `json:"functionName"`
	FunctionAuthor string              `json:"functionAuthor"`
	ParentMenuID   string              `json:"parentMenuId,omitempty"`
	TplCategory    string              `json:"tplCategory"`
	Columns        []BatchColumnContext `json:"columns"`
}

// BatchColumnContext 字段摘要。
type BatchColumnContext struct {
	ColumnID      string `json:"columnId"`
	ColumnName    string `json:"columnName"`
	ColumnComment string `json:"columnComment"`
	ColumnType    string `json:"columnType"`
	JavaType      string `json:"javaType"`
	JavaField     string `json:"javaField"`
	IsInsert      string `json:"isInsert"`
	IsEdit        string `json:"isEdit"`
	IsList        string `json:"isList"`
	IsQuery       string `json:"isQuery"`
	HTMLType      string `json:"htmlType"`
	DictType      string `json:"dictType"`
}

// BatchTableFieldPatch 表级修改。
type BatchTableFieldPatch struct {
	TableID string            `json:"tableId"`
	Fields  map[string]string `json:"fields"`
}

// BatchColumnFieldPatch 字段级修改。
type BatchColumnFieldPatch struct {
	TableID  string            `json:"tableId"`
	ColumnID string            `json:"columnId"`
	Fields   map[string]string `json:"fields"`
}

// BatchChatResult AI 解析结果。
type BatchChatResult struct {
	Reply         string                  `json:"reply"`
	TableChanges  []BatchTableFieldPatch  `json:"tableChanges"`
	ColumnChanges []BatchColumnFieldPatch `json:"columnChanges"`
}

// BatchChat 根据对话与表上下文生成批量修改方案。
func (s *Service) BatchChat(ctx context.Context, tables []BatchTableContext, history []BatchChatMessage) (*BatchChatResult, *ResolvedModel, error) {
	if len(tables) == 0 {
		return nil, nil, fmt.Errorf("请至少选择一张表")
	}
	if len(history) == 0 {
		return nil, nil, fmt.Errorf("请输入修改说明")
	}
	last := history[len(history)-1]
	if strings.TrimSpace(last.Content) == "" {
		return nil, nil, fmt.Errorf("请输入修改说明")
	}
	if last.Role != string(RoleUser) && last.Role != "user" {
		return nil, nil, fmt.Errorf("最后一条消息须为用户输入")
	}

	ctxJSON, _ := json.Marshal(tables)
	system := buildBatchChatSystemPrompt()
	msgs := []Message{{Role: RoleSystem, Content: system}}
	msgs = append(msgs, Message{
		Role:    RoleUser,
		Content: fmt.Sprintf("当前选中的生成配置表（JSON）：\n%s", string(ctxJSON)),
	})
	for i, m := range history {
		if i == len(history)-1 {
			break
		}
		role := RoleUser
		if m.Role == string(RoleAssistant) || m.Role == "assistant" {
			role = RoleAssistant
		}
		if strings.TrimSpace(m.Content) == "" {
			continue
		}
		msgs = append(msgs, Message{Role: role, Content: m.Content})
	}
	msgs = append(msgs, Message{Role: RoleUser, Content: last.Content})

	resolved, resp, err := s.chatResolved(ctx, ResolveContext{TaskRole: model.AIModelRoleReasoning}, ChatRequest{Messages: msgs})
	if err != nil {
		return nil, nil, err
	}
	result, err := parseBatchChatResult(resp.Message.Content)
	if err != nil {
		return nil, resolved, err
	}
	return result, resolved, nil
}

func buildBatchChatSystemPrompt() string {
	return `你是 mgl-kernel 代码生成器的配置助手。用户已勾选多张表的生成配置，会描述希望批量修改的内容。

严格只输出 JSON，不要 Markdown 代码块，不要额外说明。格式：
{
  "reply": "面向用户的简短中文说明（做了什么、未改什么）",
  "tableChanges": [{"tableId":"字符串","fields":{"字段名":"新值"}}],
  "columnChanges": [{"tableId":"字符串","columnId":"字符串","fields":{"字段名":"新值"}}]
}

可修改的表级字段（fields 键）：tableComment, className, tplCategory(crud|tree), packageName, moduleName, businessName, functionName, functionAuthor, parentMenuId
可修改的字段级字段（fields 键）：columnComment, javaType, javaField, isInsert, isEdit, isList, isQuery, queryType, htmlType, dictType
布尔型字段用 "1" 或 "0"。

规则：
- 仅输出需要变更的字段；无变更时 tableChanges/columnChanges 为空数组
- tableId、columnId 必须来自用户提供的 JSON，不要编造
- 批量统一修改时，对每张相关表分别给出 tableChanges
- 字段注释/翻译类任务用 columnChanges
- 无法执行或信息不足时，在 reply 说明原因，changes 留空`
}

func parseBatchChatResult(content string) (*BatchChatResult, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var parsed BatchChatResult
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("解析 AI 响应失败: %w", err)
	}
	if strings.TrimSpace(parsed.Reply) == "" {
		parsed.Reply = "已完成处理"
	}
	return &parsed, nil
}
