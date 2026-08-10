//go:build ignore

package render

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/viant/velty"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// vmColumn / vmTable 字段名与 .vm 中 $column.javaField、$table.crud 等保持一致（velty 按名称反射）。
type vmColumn struct {
	columnName    string
	columnComment string
	columnType    string
	javaType      string
	javaField     string
	isPk          int
	isIncrement   int
	isRequired    int
	isInsert      int
	isEdit        int
	isList        int
	isQuery       int
	queryType     string
	htmlType      string
	dictType      string
	pk            bool
	required      bool
	query         bool
	insert        bool
	edit          bool
	list          bool
}

type vmTable struct {
	crud    bool
	tree    bool
	menuIds []int64
	inner   *model.GenTable
}

func (t *vmTable) IsSuperColumn(javaField string) bool {
	if t.inner == nil {
		return false
	}
	return t.inner.IsSuperColumn(javaField)
}

func (c vmColumn) ReadConverterExp() string {
	return c.columnComment
}

func newVMColumn(c model.GenTableColumn) vmColumn {
	yes := func(s string) bool { return s == model.Require }
	return vmColumn{
		columnName:    c.ColumnName,
		columnComment: c.ColumnComment,
		columnType:    c.ColumnType,
		javaType:      c.JavaType,
		javaField:     c.JavaField,
		isPk:          bool01(c.IsPk),
		isIncrement:   bool01(c.IsIncrement),
		isRequired:    bool01(c.IsRequired),
		isInsert:      bool01(c.IsInsert),
		isEdit:        bool01(c.IsEdit),
		isList:        bool01(c.IsList),
		isQuery:       bool01(c.IsQuery),
		queryType:     c.QueryType,
		htmlType:      c.HTMLType,
		dictType:      c.DictType,
		pk:            yes(c.IsPk),
		required:      yes(c.IsRequired),
		query:         yes(c.IsQuery),
		insert:        yes(c.IsInsert),
		edit:          yes(c.IsEdit),
		list:          yes(c.IsList),
	}
}

func bool01(s string) int {
	if s == model.Require {
		return 1
	}
	return 0
}

func buildVeltyVars(ctx *gen.RenderContext) map[string]any {
	cols := make([]vmColumn, len(ctx.Columns))
	for i, c := range ctx.Columns {
		cols[i] = newVMColumn(c)
	}
	var pk vmColumn
	if ctx.PkColumn != nil {
		pk = newVMColumn(*ctx.PkColumn)
	}
	tbl := &vmTable{
		crud:    ctx.Table != nil && ctx.Table.IsCrud(),
		tree:    ctx.Table != nil && ctx.Table.IsTree(),
		menuIds: nil,
		inner:   ctx.Table,
	}
	if ctx.Table != nil && len(ctx.Table.MenuIDs) > 0 {
		tbl.menuIds = append([]int64(nil), ctx.Table.MenuIDs...)
	}
	childrenDecl := ""
	if ctx.Table != nil && ctx.Table.IsTree() {
		childrenDecl = fmt.Sprintf("children: %sVO[];", ctx.BusinessNameCap)
	}
	bizVo := ctx.BusinessNameCap + "VO"
	bizForm := ctx.BusinessNameCap + "Form"
	bizQuery := ctx.BusinessNameCap + "Query"
	return map[string]any{
		"tplCategory":      ctx.TplCategory,
		"tableName":        ctx.TableName,
		"functionName":     ctx.FunctionName,
		"ClassName":        ctx.ClassName,
		"className":        ctx.ClassNameLower,
		"moduleName":       ctx.ModuleName,
		"BusinessName":     ctx.BusinessNameCap,
		"businessName":     ctx.BusinessName,
		"api":              ctx.API,
		"basePackage":      ctx.BasePackage,
		"packageName":      ctx.PackageName,
		"author":           ctx.Author,
		"datetime":         ctx.Datetime,
		"Entity":           "",
		"IsTenant":         0,
		"pkColumn":         pk,
		"importList":       ctx.ImportList,
		"permissionPrefix": ctx.PermissionPrefix,
		"columns":          cols,
		"column":           vmColumn{},
		"foreach":          velty.ForEachInfo{Count: 1, Index: 0},
		"importItem":       "",
		"importStmt":       "",
		"dq":               `"`,
		"lb":               "{",
		"rb":               "}",
		"childrenDecl":     childrenDecl,
		"tsDeclId":         ": string | number;",
		"tsColonString":    ": string;",
		"tsColonNumber":    ": number;",
		"tsColonBoolean":   ": boolean;",
		"optMark":          "?",
		"lbrace":           "{",
		"rbrace":           "}",
		"extBase":          "extends BaseEntity",
		"extPageQuery":     "extends PageQuery",
		"bizVo":            bizVo,
		"bizForm":          bizForm,
		"bizQuery":         bizQuery,
		"table":            tbl,
		"dicts":            ctx.Dicts,
		"parentMenuId":     ctx.ParentMenuID,
		"treeCode":         ctx.TreeCode,
		"treeParentCode":   ctx.TreeParentCode,
		"treeName":         ctx.TreeName,
		"expandColumn":     ctx.ExpandColumn,
		"tree_parent_code": fmtAnyString(ctx.TreeParentCodeRaw),
		"tree_name":        fmtAnyString(ctx.TreeNameRaw),
	}
}

func fmtAnyString(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

var (
	reTableIsSuper       = regexp.MustCompile(`\$table\.isSuperColumn\b`)
	reSingleQuoted       = regexp.MustCompile(`'([^'\\]*)'`)
	reSubstrUpper        = regexp.MustCompile(`(\$[a-zA-Z0-9_.]+)\.substring\(([^,]+),\s*([^)]+)\)\.toUpperCase\(\)`)
	reSubstring2         = regexp.MustCompile(`(\$[a-zA-Z0-9_.]+)\.substring\(([^,]+),\s*([^)]+)\)`)
	reSubstring1         = regexp.MustCompile(`(\$[a-zA-Z0-9_.]+)\.substring\(([^,)]+)\)`)
	reIndexOf            = regexp.MustCompile(`(\$[a-zA-Z0-9_.]+)\.indexOf\(([^)]+)\)`)
	reReplace            = regexp.MustCompile(`((?:\$[a-zA-Z][a-zA-Z0-9_]*|Strings\.ReplaceAll\([^)]+\)))\.replace\(([^,]+),\s*([^)]+)\)`)
	reReadConverterExp       = regexp.MustCompile(`\$column\.readConverterExp\(\)`)
	reForeachCount           = regexp.MustCompile(`\$foreach\.count\b`)
	reColumnsSize            = regexp.MustCompile(`\$columns\.size\(\)`)
	reForeachIndex           = regexp.MustCompile(`\$\{foreach\.index\}`)
	reDollarColumnField      = regexp.MustCompile(`\$\{column\.javaField\}`)
	reDollarPkColumnField    = regexp.MustCompile(`\$\{pkColumn\.javaField\}`)
	reToLowerCase            = regexp.MustCompile(`(\$[a-zA-Z0-9_.]+)\.toLowerCase\(\)`)
	reDictTypeAnd            = regexp.MustCompile(`\$\{column\.dictType\}\s*&&\s*\$\{column\.dictType\}\s*!=\s*''`)
	reDictsNotEmpty          = regexp.MustCompile(`#if\(\$\{dicts\}\s*!=\s*''\)`)
	reStrTruthyAnd           = regexp.MustCompile(`(\$[a-zA-Z][a-zA-Z0-9_]*)\s*&&\s*""\s*!=\s*(\$[a-zA-Z][a-zA-Z0-9_]*)`)
	reStrTruthyAndRev        = regexp.MustCompile(`""\s*!=\s*(\$[a-zA-Z][a-zA-Z0-9_]*)\s*&&\s*(\$[a-zA-Z][a-zA-Z0-9_]*)`)
	reDictTypeTruthy         = regexp.MustCompile(`&&\s*\$dictType\)`)
)

// preprocessVMTemplate 将 .vm 调整为 velty 可编译（Velocity 语法，velty 执行）。
func preprocessVMTemplate(src string) string {
	s := reForeachCount.ReplaceAllString(src, `$foreach.Count`)
	s = reColumnsSize.ReplaceAllString(s, `len($columns)`)
	s = reForeachIndex.ReplaceAllString(s, `$foreach.Index`)
	s = reDollarColumnField.ReplaceAllString(s, `$column.javaField`)
	s = reDollarPkColumnField.ReplaceAllString(s, `$pkColumn.javaField`)
	s = reDictsNotEmpty.ReplaceAllString(s, `#if($dicts != "")`)
	s = reReadConverterExp.ReplaceAllString(s, `$column.ReadConverterExp()`)
	s = reDictTypeAnd.ReplaceAllString(s, `$column.dictType != ""`)
	s = reStrTruthyAnd.ReplaceAllString(s, `$1 != "" && $2 != ""`)
	s = reStrTruthyAndRev.ReplaceAllString(s, `$1 != "" && $2 != ""`)
	s = reDictTypeTruthy.ReplaceAllString(s, `&& $dictType != "")`)
	s = reTableIsSuper.ReplaceAllString(s, "$$table.IsSuperColumn")
	s = reSingleQuoted.ReplaceAllString(s, `"$1"`)
	s = reToLowerCase.ReplaceAllString(s, `Strings.ToLower($1)`)
	s = reSubstrUpper.ReplaceAllString(s, `Strings.ToUpper(substr($1, $2, $3))`)
	s = reSubstring2.ReplaceAllString(s, `substr($1, $2, $3)`)
	s = reSubstring1.ReplaceAllString(s, `substr($1, $2, -1)`)
	s = reIndexOf.ReplaceAllString(s, `Strings.Index($1, $2)`)
	for strings.Contains(s, ".replace(") {
		ns := reReplace.ReplaceAllString(s, `Strings.ReplaceAll($1, $2, $3)`)
		if ns == s {
			break
		}
		s = ns
	}
	return s
}

// veltySampleVars 供 velty Planner 预定义变量类型（与 buildVeltyVars 键一致）。
func veltySampleVars() map[string]any {
	ctx := &gen.RenderContext{
		TplCategory: model.TplCRUD,
		Columns:     []model.GenTableColumn{{JavaField: "id", JavaType: "Long"}},
		Table:       &model.GenTable{TplCategory: model.TplCRUD},
		ImportList:  []string{"java.util.List"},
	}
	return buildVeltyVars(ctx)
}
