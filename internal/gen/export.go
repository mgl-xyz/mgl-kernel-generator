package gen

import (
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

const (
	ExportPartDomain      = "domain"
	ExportPartVo          = "vo"
	ExportPartBo          = "bo"
	ExportPartMapper      = "mapper"
	ExportPartService     = "service"
	ExportPartServiceImpl = "serviceImpl"
	ExportPartController  = "controller"
	ExportPartMapperXml   = "mapperXml"
	ExportPartSQL         = "sql"
	ExportPartAPI         = "api"
	ExportPartTypes       = "types"
	ExportPartVue         = "vue"
)

// ExportPartInfo 供 API / 前端展示导出项。
type ExportPartInfo struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// SQLDBTypeInfo 支持的 SQL 脚本数据库类型。
type SQLDBTypeInfo struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ExportOptions 生成时勾选的导出范围；Parts 为空表示全部。
type ExportOptions struct {
	Parts  []string
	SQLDBs []string
}

var exportPartsMeta = []ExportPartInfo{
	{ExportPartDomain, "Entity (domain)"},
	{ExportPartVo, "VO"},
	{ExportPartBo, "BO"},
	{ExportPartMapper, "Mapper 接口"},
	{ExportPartService, "Service 接口"},
	{ExportPartServiceImpl, "Service 实现"},
	{ExportPartController, "Controller"},
	{ExportPartMapperXml, "Mapper XML"},
	{ExportPartSQL, "SQL 脚本"},
	{ExportPartAPI, "前端 API"},
	{ExportPartTypes, "前端 Types"},
	{ExportPartVue, "Vue 页面"},
}

var supportedSQLDBTypes = []SQLDBTypeInfo{
	{"mysql", "MySQL"},
	{"oracle", "Oracle"},
	{"postgres", "PostgreSQL"},
	{"sqlserver", "SQL Server"},
}

func ExportPartsMeta() []ExportPartInfo {
	out := make([]ExportPartInfo, len(exportPartsMeta))
	copy(out, exportPartsMeta)
	return out
}

func SupportedSQLDBTypes() []SQLDBTypeInfo {
	out := make([]SQLDBTypeInfo, len(supportedSQLDBTypes))
	copy(out, supportedSQLDBTypes)
	return out
}

func AllExportPartValues() []string {
	out := make([]string, len(exportPartsMeta))
	for i, p := range exportPartsMeta {
		out[i] = p.Value
	}
	return out
}

// NormalizeSQLDBKind 将数据源类型或别名规范为 SQL 模板键。
func NormalizeSQLDBKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "oracle":
		return "oracle"
	case "postgres", "postgresql":
		return "postgres"
	case "sqlserver", "mssql":
		return "sqlserver"
	default:
		return "mysql"
	}
}

// SQLDBKindFromModel 将 model.DbType 转为 SQL 模板键。
func SQLDBKindFromModel(dbType model.DbType) string {
	switch dbType {
	case model.DbOracle:
		return "oracle"
	case model.DbPostgreSQL:
		return "postgres"
	case model.DbSQLServer:
		return "sqlserver"
	default:
		return "mysql"
	}
}

func SqlTemplateForDB(dbKind string) string {
	switch NormalizeSQLDBKind(dbKind) {
	case "oracle":
		return "go/sql/oracle/sql.tmpl"
	case "postgres":
		return "go/sql/postgres/sql.tmpl"
	case "sqlserver":
		return "go/sql/sqlserver/sql.tmpl"
	default:
		return "go/sql/sql.tmpl"
	}
}

func baseTemplatesGo(tplCategory string) []string {
	templates := []string{
		"go/java/domain.java.tmpl",
		"go/java/vo.java.tmpl",
		"go/java/bo.java.tmpl",
		"go/java/mapper.java.tmpl",
		"go/java/service.java.tmpl",
		"go/java/serviceImpl.java.tmpl",
		"go/java/controller.java.tmpl",
		"go/xml/mapper.xml.tmpl",
		"go/ts/api.ts.tmpl",
		"go/ts/types.ts.tmpl",
	}
	switch tplCategory {
	case model.TplCRUD:
		templates = append(templates, "go/vue/index.vue.tmpl")
	case model.TplTree:
		templates = append(templates, "go/vue/index-tree.vue.tmpl")
	}
	return templates
}

// TemplatePartKey 返回模板对应的导出项键。
func TemplatePartKey(template string) string {
	switch {
	case strings.Contains(template, "domain.java"):
		return ExportPartDomain
	case strings.Contains(template, "vo.java"):
		return ExportPartVo
	case strings.Contains(template, "bo.java"):
		return ExportPartBo
	case strings.Contains(template, "mapper.java"):
		return ExportPartMapper
	case strings.Contains(template, "serviceImpl.java"):
		return ExportPartServiceImpl
	case strings.Contains(template, "service.java"):
		return ExportPartService
	case strings.Contains(template, "controller.java"):
		return ExportPartController
	case strings.Contains(template, "mapper.xml"):
		return ExportPartMapperXml
	case strings.Contains(template, "/sql"):
		return ExportPartSQL
	case strings.Contains(template, "api.ts"):
		return ExportPartAPI
	case strings.Contains(template, "types.ts"):
		return ExportPartTypes
	case strings.Contains(template, "index.vue"), strings.Contains(template, "index-tree.vue"):
		return ExportPartVue
	default:
		return ""
	}
}

func wantsPart(parts []string, part string) bool {
	if len(parts) == 0 {
		return true
	}
	for _, p := range parts {
		if p == part {
			return true
		}
	}
	return false
}

func WantsExportPart(opts ExportOptions, part string) bool {
	return wantsPart(opts.Parts, part)
}

func resolveSQLDBKinds(defaultDBKind string, opts ExportOptions) []string {
	if !wantsPart(opts.Parts, ExportPartSQL) {
		return nil
	}
	if len(opts.SQLDBs) > 0 {
		seen := make(map[string]struct{}, len(opts.SQLDBs))
		out := make([]string, 0, len(opts.SQLDBs))
		for _, k := range opts.SQLDBs {
			n := NormalizeSQLDBKind(k)
			if _, ok := seen[n]; ok {
				continue
			}
			seen[n] = struct{}{}
			out = append(out, n)
		}
		return out
	}
	return []string{NormalizeSQLDBKind(defaultDBKind)}
}

// ResolveTemplates 按导出选项解析待渲染模板列表。
func ResolveTemplates(engine, tplCategory, defaultDBKind string, opts ExportOptions) []string {
	_ = engine
	templates := baseTemplatesGo(tplCategory)
	for _, db := range resolveSQLDBKinds(defaultDBKind, opts) {
		templates = append(templates, SqlTemplateForDB(db))
	}
	if len(opts.Parts) == 0 {
		return templates
	}
	filtered := make([]string, 0, len(templates))
	for _, tpl := range templates {
		if key := TemplatePartKey(tpl); key != "" && wantsPart(opts.Parts, key) {
			filtered = append(filtered, tpl)
		}
	}
	return filtered
}

func sqlOutputSuffix(template string) string {
	switch {
	case strings.Contains(template, "/oracle/"):
		return ".oracle"
	case strings.Contains(template, "/postgres/"):
		return ".postgres"
	case strings.Contains(template, "/sqlserver/"):
		return ".sqlserver"
	default:
		return ""
	}
}
