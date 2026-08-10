package model

import "time"

const (
	BuiltinTemplateSetID   = 1
	BuiltinTemplateSetCode = "builtin"

	TemplateTplCategoryAll  = "all"
	TemplateTplCategoryCRUD = "crud"
	TemplateTplCategoryTree = "tree"
)

// TemplateSet 模板套件。
type TemplateSet struct {
	ID          int64      `json:"id,string"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	IsBuiltin   bool       `json:"isBuiltin"`
	IsDefault   bool       `json:"isDefault"`
	Enabled     bool       `json:"enabled"`
	SortOrder   int        `json:"sortOrder"`
	FileCount   int        `json:"fileCount,omitempty"`
	CreateTime  *time.Time `json:"createTime,omitempty"`
	UpdateTime  *time.Time `json:"updateTime,omitempty"`
}

// TemplateFile 单条模板文件。
type TemplateFile struct {
	ID          int64      `json:"id,string"`
	SetID       int64      `json:"setId,string"`
	PartKey     string     `json:"partKey"`
	FilePath    string     `json:"filePath"`
	TplCategory string     `json:"tplCategory"`
	SQLDBKind   string     `json:"sqlDbKind,omitempty"`
	Content     string     `json:"content,omitempty"`
	CreateTime  *time.Time `json:"createTime,omitempty"`
	UpdateTime  *time.Time `json:"updateTime,omitempty"`
}
