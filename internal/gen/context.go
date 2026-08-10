package gen

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// RenderContext Velocity 模板上下文（对齐 VelocityUtils.prepareContext）。
type RenderContext struct {
	TplCategory      string
	TableName        string
	FunctionName     string
	ClassName        string
	ClassNameLower   string
	ModuleName            string
	BusinessName          string
	BusinessNameCap       string
	FrontendRelDir string // 前端 api/views 相对路径（如 v2/vehicle/vehicleCars）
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

func PrepareContext(table *model.GenTable) *RenderContext {
	NormalizeColumnComments(table.Columns)
	moduleName, businessName, packageName := TableGenNames(table)
	functionName := NormalizeColumnComment(table.FunctionName)

	ctx := &RenderContext{
		TplCategory:      table.TplCategory,
		TableName:        table.TableName,
		FunctionName:     functionName,
		ClassName:        table.ClassName,
		ClassNameLower:   Uncapitalize(table.ClassName),
		ModuleName:          moduleName,
		BusinessName:        businessName,
		BusinessNameCap:     Capitalize(businessName),
		FrontendRelDir: FrontendRelDir(moduleName, businessName),
		API:              BusinessNameToAPIPath(businessName, moduleName),
		BasePackage:      GetPackagePrefix(packageName),
		PackageName:      packageName,
		Author:           table.FunctionAuthor,
		Datetime:         time.Now().Format("2006-01-02"),
		PkColumn:         table.PkColumn,
		ImportList:       importList(table),
		PermissionPrefix: fmt.Sprintf("%s:%s", moduleName, businessName),
		Columns:          table.Columns,
		Table:            table,
		Dicts:            dicts(table),
	}
	if functionName == "" {
		ctx.FunctionName = "【请填写功能名称】"
	}
	setMenuContext(ctx, table)
	if table.TplCategory == model.TplTree {
		setTreeContext(ctx, table)
	}
	return ctx
}

func setMenuContext(ctx *RenderContext, table *model.GenTable) {
	opts := parseOptionsMap(table.Options)
	if v, ok := opts["parentMenuId"]; ok && fmt.Sprint(v) != "" {
		ctx.ParentMenuID = fmt.Sprint(v)
	} else {
		ctx.ParentMenuID = "3"
	}
}

func setTreeContext(ctx *RenderContext, table *model.GenTable) {
	opts := parseOptionsMap(table.Options)
	ctx.TreeCode = toCamelCaseKey(opts, "treeCode")
	ctx.TreeParentCode = toCamelCaseKey(opts, "treeParentCode")
	ctx.TreeName = toCamelCaseKey(opts, "treeName")
	ctx.ExpandColumn = expandColumn(table, getStr(opts, "treeName"))
	if v, ok := opts["treeParentCode"]; ok {
		ctx.TreeParentCodeRaw = v
	}
	if v, ok := opts["treeName"]; ok {
		ctx.TreeNameRaw = v
	}
}

func parseOptionsMap(raw string) map[string]any {
	if raw == "" {
		return map[string]any{}
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(raw), &m)
	if m == nil {
		return map[string]any{}
	}
	return m
}

func getStr(m map[string]any, k string) string {
	if v, ok := m[k]; ok {
		return fmt.Sprint(v)
	}
	return ""
}

func toCamelCaseKey(m map[string]any, k string) string {
	s := getStr(m, k)
	if s == "" {
		return ""
	}
	return ToCamelCase(strings.ToLower(s))
}

func expandColumn(table *model.GenTable, treeName string) int {
	num := 0
	for _, col := range table.Columns {
		if col.IsList == model.Require {
			num++
			if col.ColumnName == treeName {
				break
			}
		}
	}
	return num
}

func importList(table *model.GenTable) []string {
	set := map[string]struct{}{}
	for _, col := range table.Columns {
		if col.IsSuperColumn() {
			continue
		}
		switch col.JavaType {
		case TypeDate:
			set["java.util.Date"] = struct{}{}
			set["com.fasterxml.jackson.annotation.JsonFormat"] = struct{}{}
		case TypeBigDecimal:
			set["java.math.BigDecimal"] = struct{}{}
		}
		if col.HTMLType == HTMLImageUpload {
			set["pub.mgl.kernel.translation.annotation.Translation"] = struct{}{}
			set["pub.mgl.kernel.translation.constant.TransConstant"] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	return out
}

func dicts(table *model.GenTable) string {
	set := map[string]struct{}{}
	for _, col := range table.Columns {
		if col.IsSuperColumn() {
			continue
		}
		if col.DictType != "" && (col.HTMLType == HTMLSelect || col.HTMLType == HTMLRadio || col.HTMLType == HTMLCheckbox) {
			set["'"+col.DictType+"'"] = struct{}{}
		}
	}
	parts := make([]string, 0, len(set))
	for k := range set {
		parts = append(parts, k)
	}
	return strings.Join(parts, ", ")
}

// ToVelocityMap 供 velty 渲染时构建变量（历史命名保留）。
func (c *RenderContext) ToVelocityMap() map[string]any {
	return map[string]any{
		"tplCategory":      c.TplCategory,
		"tableName":        c.TableName,
		"functionName":     c.FunctionName,
		"ClassName":        c.ClassName,
		"className":        c.ClassNameLower,
		"moduleName":       c.ModuleName,
		"BusinessName":     c.BusinessNameCap,
		"businessName":     c.BusinessName,
		"api":              c.API,
		"basePackage":      c.BasePackage,
		"packageName":      c.PackageName,
		"author":           c.Author,
		"datetime":         c.Datetime,
		"pkColumn":         c.PkColumn,
		"importList":       c.ImportList,
		"permissionPrefix": c.PermissionPrefix,
		"columns":          c.Columns,
		"table":            c.Table,
		"dicts":            c.Dicts,
		"parentMenuId":     c.ParentMenuID,
		"treeCode":         c.TreeCode,
		"treeParentCode":   c.TreeParentCode,
		"treeName":         c.TreeName,
		"expandColumn":     c.ExpandColumn,
		"tree_parent_code": c.TreeParentCodeRaw,
		"tree_name":        c.TreeNameRaw,
	}
}

const (
	projectPath = "main/java"
	mybatisPath = "main/resources/mapper"
)

func TemplateList(engine, tplCategory, dbKind string) []string {
	_ = engine
	return templateListGo(tplCategory, dbKind)
}

func templateListVM(tplCategory, dbKind string) []string {
	templates := []string{
		"vm/java/domain.java.vm",
		"vm/java/vo.java.vm",
		"vm/java/bo.java.vm",
		"vm/java/mapper.java.vm",
		"vm/java/service.java.vm",
		"vm/java/serviceImpl.java.vm",
		"vm/java/controller.java.vm",
		"vm/xml/mapper.xml.vm",
	}
	switch strings.ToLower(dbKind) {
	case "oracle":
		templates = append(templates, "vm/sql/oracle/sql.vm")
	case "postgres", "postgresql":
		templates = append(templates, "vm/sql/postgres/sql.vm")
	case "sqlserver":
		templates = append(templates, "vm/sql/sqlserver/sql.vm")
	default:
		templates = append(templates, "vm/sql/sql.vm")
	}
	templates = append(templates, "vm/ts/api.ts.vm", "vm/ts/types.ts.vm")
	switch tplCategory {
	case model.TplCRUD:
		templates = append(templates, "vm/vue/index.vue.vm")
	case model.TplTree:
		templates = append(templates, "vm/vue/index-tree.vue.vm")
	}
	return templates
}

func templateListGo(tplCategory, dbKind string) []string {
	return ResolveTemplates(TemplateEngineGo, tplCategory, dbKind, ExportOptions{})
}

func OutputFileName(template string, table *model.GenTable) string {
	moduleName, businessName, packageName := TableGenNames(table)
	className := table.ClassName
	javaPath := projectPath + "/" + strings.ReplaceAll(packageName, ".", "/")
	mybatis := mybatisPath + "/" + moduleName
	if bizSeg := BusinessPackageSegment(businessName, moduleName); bizSeg != "" {
		mybatis += "/" + bizSeg
	}

	switch {
	case strings.Contains(template, "domain.java"):
		return fmt.Sprintf("%s/domain/%s.java", javaPath, className)
	case strings.Contains(template, "vo.java"):
		return fmt.Sprintf("%s/domain/vo/%sVo.java", javaPath, className)
	case strings.Contains(template, "bo.java"):
		return fmt.Sprintf("%s/domain/bo/%sBo.java", javaPath, className)
	case strings.Contains(template, "mapper.java"):
		return fmt.Sprintf("%s/mapper/%sMapper.java", javaPath, className)
	case strings.Contains(template, "service.java") && !strings.Contains(template, "serviceImpl"):
		return fmt.Sprintf("%s/service/I%sService.java", javaPath, className)
	case strings.Contains(template, "serviceImpl.java"):
		return fmt.Sprintf("%s/service/impl/%sServiceImpl.java", javaPath, className)
	case strings.Contains(template, "controller.java"):
		return fmt.Sprintf("%s/controller/%sController.java", javaPath, className)
	case strings.Contains(template, "mapper.xml"):
		return fmt.Sprintf("%s/%sMapper.xml", mybatis, className)
	case strings.Contains(template, "/sql"):
		return businessName + "Menu" + sqlOutputSuffix(template) + ".sql"
	case strings.Contains(template, "api.ts"):
		return fmt.Sprintf("api/%s/index.ts", FrontendRelDir(moduleName, businessName))
	case strings.Contains(template, "types.ts"):
		return fmt.Sprintf("api/%s/types.ts", FrontendRelDir(moduleName, businessName))
	case strings.Contains(template, "index.vue"), strings.Contains(template, "index-tree.vue"):
		return fmt.Sprintf("views/%s/index.vue", FrontendRelDir(moduleName, businessName))
	default:
		return template
	}
}

func GenPath(table *model.GenTable, template string) string {
	name := OutputFileName(template, table)
	if table.GenPath == "/" {
		return name
	}
	if table.GenPath == "" {
		return name
	}
	return strings.TrimRight(table.GenPath, "/\\") + "/" + name
}

func SkipWriteToDisk(template string) bool {
	keys := []string{"/sql", "api.ts", "types.ts", "index.vue", "index-tree.vue"}
	for _, k := range keys {
		if strings.Contains(template, k) {
			return true
		}
	}
	return false
}
