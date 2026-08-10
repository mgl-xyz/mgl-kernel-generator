package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// TemplateImportInput AI 导入模板请求。
type TemplateImportInput struct {
	PartKey     string `json:"partKey"`
	TplCategory string `json:"tplCategory"`
	SQLDBKind   string `json:"sqlDbKind"`
	SourceCode  string `json:"sourceCode"`
	Hint        string `json:"hint"`
}

// TemplateImportResult AI 转换结果。
type TemplateImportResult struct {
	PartKey     string `json:"partKey"`
	FilePath    string `json:"filePath"`
	TplCategory string `json:"tplCategory"`
	SQLDBKind   string `json:"sqlDbKind"`
	Content     string `json:"content"`
	Explanation string `json:"explanation,omitempty"`
}

func defaultFilePath(partKey, tplCategory, sqlDBKind string) string {
	switch partKey {
	case gen.ExportPartDomain:
		return "go/java/domain.java.tmpl"
	case gen.ExportPartVo:
		return "go/java/vo.java.tmpl"
	case gen.ExportPartBo:
		return "go/java/bo.java.tmpl"
	case gen.ExportPartMapper:
		return "go/java/mapper.java.tmpl"
	case gen.ExportPartService:
		return "go/java/service.java.tmpl"
	case gen.ExportPartServiceImpl:
		return "go/java/serviceImpl.java.tmpl"
	case gen.ExportPartController:
		return "go/java/controller.java.tmpl"
	case gen.ExportPartMapperXml:
		return "go/xml/mapper.xml.tmpl"
	case gen.ExportPartAPI:
		return "go/ts/api.ts.tmpl"
	case gen.ExportPartTypes:
		return "go/ts/types.ts.tmpl"
	case gen.ExportPartVue:
		if tplCategory == model.TplTree {
			return "go/vue/index-tree.vue.tmpl"
		}
		return "go/vue/index.vue.tmpl"
	case gen.ExportPartSQL:
		return gen.SqlTemplateForDB(sqlDBKind)
	default:
		return ""
	}
}

func inferPartKeyFromCode(code string) string {
	lower := strings.ToLower(code)
	switch {
	case strings.Contains(lower, "@restcontroller") || strings.Contains(lower, "controller"):
		return gen.ExportPartController
	case strings.Contains(lower, "mapper.xml") || strings.Contains(lower, "<mapper"):
		return gen.ExportPartMapperXml
	case strings.Contains(lower, "interface") && strings.Contains(lower, "mapper"):
		return gen.ExportPartMapper
	case strings.Contains(lower, "serviceimpl") || strings.Contains(lower, "implements i"):
		return gen.ExportPartServiceImpl
	case strings.Contains(lower, "interface i") && strings.Contains(lower, "service"):
		return gen.ExportPartService
	case strings.Contains(lower, "vo ") || strings.HasSuffix(strings.TrimSpace(lower), "vo"):
		return gen.ExportPartVo
	case strings.Contains(lower, "bo ") || strings.HasSuffix(strings.TrimSpace(lower), "bo"):
		return gen.ExportPartBo
	case strings.Contains(lower, "<template") || strings.Contains(lower, "defineprops"):
		return gen.ExportPartVue
	case strings.Contains(lower, "export interface") || strings.Contains(lower, "export type"):
		return gen.ExportPartTypes
	case strings.Contains(lower, "export function") || strings.Contains(lower, "export const"):
		return gen.ExportPartAPI
	case strings.Contains(lower, "create table"):
		return gen.ExportPartSQL
	default:
		return gen.ExportPartDomain
	}
}

// ImportTemplate 将用户粘贴的源码转为 Go text/template。
func (s *Service) ImportTemplate(ctx context.Context, rc ResolveContext, in TemplateImportInput) (*TemplateImportResult, *ResolvedModel, error) {
	source := strings.TrimSpace(in.SourceCode)
	if source == "" {
		return nil, nil, fmt.Errorf("请粘贴待转换的源码")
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
		return nil, nil, fmt.Errorf("无法识别模板类型 partKey=%s", partKey)
	}

	system, user := buildTemplateImportPrompt(partKey, filePath, tplCategory, in.Hint, source)
	if rc.TaskRole == "" {
		rc.TaskRole = model.AIModelRoleGeneral
	}
	if rc.TimeoutSec == 0 {
		rc.TimeoutSec = s.cfg.TimeoutSec
	}
	if rc.TimeoutSec < 300 {
		rc.TimeoutSec = 300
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
	result, err := parseTemplateImportResult(resp.Message.Content, partKey, filePath, tplCategory, sqlDBKind)
	if err != nil {
		return nil, resolved, err
	}
	return result, resolved, nil
}

func buildTemplateImportPrompt(partKey, filePath, tplCategory, hint, source string) (string, string) {
	system := `你是 mgl-kernel 代码生成器模板专家。将用户粘贴的「生成结果样例」转为 Go text/template 模板（.tmpl），供代码生成器按表元数据渲染。

严格要求：
1. 只输出 JSON，不要 Markdown 代码块，不要额外说明。
2. JSON 格式：{"content":"模板全文","explanation":"简短说明"}
3. 使用 Go text/template 语法：{{.ClassName}}、{{range .Columns}}、{{if .Pk}} 等。
4. 根对象字段：TableName, ClassName, ClassNameLower, ModuleName, BusinessName, BusinessNameCap, PackageName, BasePackage, FunctionName, Author, Datetime, API, PermissionPrefix, Columns, PkColumn, Table, TplCategory, ImportList, Dicts, ParentMenuID, TreeCode, TreeParentCode, TreeName, ExpandColumn, FrontendRelDir。
5. 列字段 ColumnName, ColumnComment, ColumnType, JavaType, JavaField, IsPk, IsInsert, IsEdit, IsList, IsQuery, QueryType, HTMLType, DictType, Sort；模板内可用 .Pk、.Insert、.Edit、.List、.Query 等布尔方法。
6. 可用函数：isSuperColumn、crud、tree、capJavaField、buildQueryWrapperLines、validationGroups、tsFieldType、menuID、lastColumn、dictsNoSymbol 等。
7. 将具体表名/类名/包名等替换为模板变量；保留 mgl-kernel 框架注解与基类约定。
8. 保留原有缩进与代码结构；不要输出 Velocity #if/#foreach，一律用 Go template。
9. CRUD 与树表分支用 {{if crud .Table}} / {{else if tree .Table}}。`

	user := fmt.Sprintf("目标 partKey: %s\n目标 filePath: %s\n模板类别 tplCategory: %s\n", partKey, filePath, tplCategory)
	if strings.TrimSpace(hint) != "" {
		user += "用户补充说明: " + strings.TrimSpace(hint) + "\n"
	}
	user += "\n待转换源码:\n" + source
	return system, user
}

type templateImportLLM struct {
	Content     string `json:"content"`
	Explanation string `json:"explanation"`
}

func parseTemplateImportResult(content, partKey, filePath, tplCategory, sqlDBKind string) (*TemplateImportResult, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var parsed templateImportLLM
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("解析 AI 响应失败: %w", err)
	}
	tmpl := strings.TrimSpace(parsed.Content)
	if tmpl == "" {
		return nil, fmt.Errorf("AI 未返回模板内容")
	}
	return &TemplateImportResult{
		PartKey:     partKey,
		FilePath:    filePath,
		TplCategory: tplCategory,
		SQLDBKind:   sqlDBKind,
		Content:     tmpl,
		Explanation: strings.TrimSpace(parsed.Explanation),
	}, nil
}
