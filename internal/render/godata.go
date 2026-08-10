package render

import (
	"fmt"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// GoData text/template 根对象（字段名与 Velocity 上下文对齐）。
type GoData struct {
	TplCategory      string
	TableName        string
	FunctionName     string
	ClassName        string
	ClassNameLower   string
	ModuleName            string
	BusinessName          string
	BusinessNameCap       string
	FrontendRelDir string
	API              string
	BasePackage      string
	PackageName      string
	Author           string
	Datetime         string
	PkColumn         *model.GenTableColumn
	ImportList       []string
	PermissionPrefix string
	Columns          []model.GenTableColumn
	Table            *model.GenTable
	Dicts            string
	ParentMenuID     string
	TreeCode         string
	TreeParentCode   string
	TreeName         string
	ExpandColumn     int
	TreeParentCodeRaw any
	TreeNameRaw       any
}

func NewGoData(ctx *gen.RenderContext) *GoData {
	return &GoData{
		TplCategory:       ctx.TplCategory,
		TableName:         ctx.TableName,
		FunctionName:      ctx.FunctionName,
		ClassName:         ctx.ClassName,
		ClassNameLower:    ctx.ClassNameLower,
		ModuleName:          ctx.ModuleName,
		BusinessName:        ctx.BusinessName,
		BusinessNameCap:     ctx.BusinessNameCap,
		FrontendRelDir: ctx.FrontendRelDir,
		API:               ctx.API,
		BasePackage:       ctx.BasePackage,
		PackageName:       ctx.PackageName,
		Author:            ctx.Author,
		Datetime:          ctx.Datetime,
		PkColumn:          ctx.PkColumn,
		ImportList:        ctx.ImportList,
		PermissionPrefix:  ctx.PermissionPrefix,
		Columns:           ctx.Columns,
		Table:             ctx.Table,
		Dicts:             ctx.Dicts,
		ParentMenuID:      ctx.ParentMenuID,
		TreeCode:          ctx.TreeCode,
		TreeParentCode:    ctx.TreeParentCode,
		TreeName:          ctx.TreeName,
		ExpandColumn:      ctx.ExpandColumn,
		TreeParentCodeRaw: ctx.TreeParentCodeRaw,
		TreeNameRaw:       ctx.TreeNameRaw,
	}
}

func goFuncs() map[string]any {
	return map[string]any{
		"isSuperColumn": func(table *model.GenTable, javaField string) bool {
			if table == nil {
				return false
			}
			return table.IsSuperColumn(javaField)
		},
		"isPk": func(col model.GenTableColumn) bool {
			return col.IsPk == model.Require
		},
		"isList": func(col model.GenTableColumn) bool {
			return col.IsList == model.Require
		},
		"isQuery": func(col model.GenTableColumn) bool {
			return col.IsQuery == model.Require
		},
		"isInsert": func(col model.GenTableColumn) bool {
			return col.IsInsert == model.Require
		},
		"isEdit": func(col model.GenTableColumn) bool {
			return col.IsEdit == model.Require
		},
		"isRequired": func(col model.GenTableColumn) bool {
			return col.IsRequired == model.Require
		},
		"menuID": func(table *model.GenTable, i int) int64 {
			if table == nil || i < 0 || i >= len(table.MenuIDs) {
				return 0
			}
			return table.MenuIDs[i]
		},
		"crud": func(table *model.GenTable) bool {
			return table != nil && table.IsCrud()
		},
		"tree": func(table *model.GenTable) bool {
			return table != nil && table.IsTree()
		},
		"eq": func(a, b any) bool {
			return fmt.Sprint(a) == fmt.Sprint(b)
		},
	}
}
