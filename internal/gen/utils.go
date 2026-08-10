package gen

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/mgl-ee/mgl-kernel-generator/internal/config"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

const (
	TypeString     = "String"
	TypeInteger    = "Integer"
	TypeLong       = "Long"
	TypeBigDecimal = "BigDecimal"
	TypeDate       = "Date"

	HTMLInput       = "input"
	HTMLTextarea    = "textarea"
	HTMLSelect      = "select"
	HTMLRadio       = "radio"
	HTMLCheckbox    = "checkbox"
	HTMLDatetime    = "datetime"
	HTMLImageUpload = "imageUpload"
	HTMLFileUpload  = "fileUpload"
	HTMLEditor      = "editor"

	QueryLike = "LIKE"
	QueryEQ   = "EQ"
)

var (
	columnTypeStr   = []string{"char", "varchar", "enum", "set", "nchar", "nvarchar", "varchar2", "nvarchar2"}
	columnTypeText  = []string{"tinytext", "text", "mediumtext", "longtext", "binary", "varbinary", "blob", "ntext", "image", "bytea"}
	columnTypeTime  = []string{"datetime", "time", "date", "timestamp", "year", "interval", "smalldatetime", "datetime2", "datetimeoffset", "timestamptz"}
	columnTypeNumber = []string{"tinyint", "smallint", "mediumint", "int", "int2", "int4", "int8", "number", "integer", "bit", "bigint", "float", "float4", "float8", "double", "decimal", "numeric", "real", "double precision", "smallserial", "serial", "bigserial", "money", "smallmoney"}

	columnNameNotAdd = []string{
		"create_dept", "create_by", "create_time", "deleted", "update_by", "update_time", "version", "tenant_id", "tenant_code",
		"creator_id", "creator_name", "create_mac", "editor_id", "editor_name", "edit_time", "edit_mac",
	}
	columnNameNotEdit  = columnNameNotAdd
	columnNameNotList  = columnNameNotAdd
	columnNameNotQuery = []string{"id", "create_dept", "create_by", "create_time", "deleted", "update_by", "update_time", "remark", "version", "tenant_id", "tenant_code"}

	// Go regexp (RE2) 不支持 Java 的 \R，等价匹配常见 Unicode 换行
	unicodeLineBreak        = regexp.MustCompile("\r\n|\n|\r|[\v\f]|\u0085|\u2028|\u2029")
	horizontalWhitespaceRun = regexp.MustCompile(`[ \t\x0B\f\xA0]+`)
	replaceTextPattern       = regexp.MustCompile(`(?:表|MGL)`)
)

func InitTable(t *model.GenTable) {
	t.ClassName = ConvertClassName(t.TableName)
	t.PackageName = config.GenPackageName
	t.ModuleName = strings.ToLower(GetModuleName(config.GenPackageName))
	t.BusinessName = GetBusinessName(t.TableName, t.ModuleName)
	comment := NormalizeColumnComment(t.TableComment)
	t.FunctionName = ReplaceText(comment)
	t.FunctionAuthor = config.GenAuthor
	if t.TplCategory == "" {
		t.TplCategory = model.TplCRUD
	}
	t.TemplateEngine = NormalizeTemplateEngine(t.TemplateEngine)
}

func NormalizeColumnComment(comment string) string {
	if comment == "" {
		return comment
	}
	s := unicodeLineBreak.ReplaceAllString(comment, " ")
	s = horizontalWhitespaceRun.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func NormalizeColumnComments(columns []model.GenTableColumn) {
	for i := range columns {
		columns[i].ColumnComment = NormalizeColumnComment(columns[i].ColumnComment)
	}
}

func InitColumnField(col *model.GenTableColumn, table *model.GenTable) {
	col.ColumnComment = NormalizeColumnComment(col.ColumnComment)
	dataType := GetDbType(col.ColumnType)
	columnName := strings.ToLower(col.ColumnName)
	col.TableID = table.TableID
	col.JavaField = ColumnNameToJavaField(columnName)
	col.JavaType = TypeString
	col.QueryType = QueryEQ

	if contains(columnTypeStr, dataType) || contains(columnTypeText, dataType) {
		length := GetColumnLength(col.ColumnType)
		if length >= 500 || contains(columnTypeText, dataType) {
			col.HTMLType = HTMLTextarea
		} else {
			col.HTMLType = HTMLInput
		}
	} else if contains(columnTypeTime, dataType) {
		col.JavaType = TypeDate
		col.HTMLType = HTMLDatetime
	} else if contains(columnTypeNumber, dataType) {
		col.HTMLType = HTMLInput
		col.JavaType = TypeLong
		if strings.EqualFold(dataType, "integer") || strings.EqualFold(col.ColumnType, "integer") {
			col.JavaType = TypeInteger
		}
	}

	if strings.EqualFold(dataType, "money") || strings.EqualFold(col.ColumnType, "money") ||
		strings.EqualFold(dataType, "numeric") || strings.EqualFold(col.ColumnType, "numeric") {
		col.JavaType = TypeBigDecimal
	}

	if !contains(columnNameNotAdd, columnName) && col.IsPk != model.Require {
		col.IsInsert = model.Require
	}
	if !contains(columnNameNotEdit, columnName) {
		col.IsEdit = model.Require
	}
	if !contains(columnNameNotList, columnName) {
		col.IsList = model.Require
	}
	if !contains(columnNameNotQuery, columnName) && col.IsPk != model.Require {
		col.IsQuery = model.Require
	}

	if strings.HasSuffix(strings.ToLower(columnName), "name") {
		col.QueryType = QueryLike
	}
	if strings.HasSuffix(strings.ToLower(columnName), "status") {
		col.HTMLType = HTMLRadio
	} else if strings.HasSuffix(strings.ToLower(columnName), "type") || strings.HasSuffix(strings.ToLower(columnName), "sex") {
		col.HTMLType = HTMLSelect
	} else if strings.HasSuffix(strings.ToLower(columnName), "image") {
		col.HTMLType = HTMLImageUpload
	} else if strings.HasSuffix(strings.ToLower(columnName), "file") {
		col.HTMLType = HTMLFileUpload
	} else if strings.HasSuffix(strings.ToLower(columnName), "content") {
		col.HTMLType = HTMLEditor
	}
}

func GetModuleName(packageName string) string {
	idx := strings.LastIndex(packageName, ".")
	if idx < 0 {
		return packageName
	}
	return packageName[idx+1:]
}

// GetBusinessName 业务名：表名去库表前缀后转小驼峰，并去掉与模块名相同的段（避免 v2/xxx_v2、system/systemUser、notify/msgNotifyReceiver）。
func GetBusinessName(tableName, moduleName string) string {
	name := stripTablePrefix(tableName)
	parts := splitNameParts(name)
	if len(parts) == 0 {
		return toLowerCamelSlug([]string{name})
	}
	return toLowerCamelSlug(stripModuleDupParts(parts, moduleName))
}

// stripModuleDupParts 去掉所有与模块名相同的段（含中间段；至少保留一段）。
// 例：模块 notify + [msg, notify, receiver] → [msg, receiver]，避免 /notify/msg/notify/receiver。
func stripModuleDupParts(parts []string, moduleName string) []string {
	mod := strings.TrimSpace(strings.ToLower(moduleName))
	if mod == "" || len(parts) <= 1 {
		return parts
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if strings.EqualFold(p, mod) {
			continue
		}
		out = append(out, p)
	}
	if len(out) == 0 {
		return parts[:1]
	}
	return out
}

func stripTablePrefix(tableName string) string {
	name := tableName
	if config.GenAutoRemovePre && config.GenTablePrefix != "" {
		for _, pre := range strings.Split(config.GenTablePrefix, ",") {
			pre = strings.TrimSpace(pre)
			if pre != "" && strings.HasPrefix(name, pre) {
				return strings.TrimPrefix(name, pre)
			}
		}
	}
	return name
}

func splitNameParts(name string) []string {
	raw := strings.FieldsFunc(name, func(r rune) bool { return r == '_' || r == '-' })
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func toLowerCamelSlug(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	var b strings.Builder
	for i, p := range parts {
		p = strings.ToLower(p)
		if p == "" {
			continue
		}
		if i == 0 {
			b.WriteString(p)
			continue
		}
		runes := []rune(p)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	return b.String()
}

func ConvertClassName(tableName string) string {
	return ToCamelCase(stripTablePrefix(tableName))
}

func ReplaceText(text string) string {
	return strings.TrimSpace(replaceTextPattern.ReplaceAllString(text, ""))
}

func GetDbType(columnType string) string {
	if i := strings.Index(columnType, "("); i > 0 {
		return strings.ToLower(columnType[:i])
	}
	return strings.ToLower(columnType)
}

func GetColumnLength(columnType string) int {
	if i := strings.Index(columnType, "("); i > 0 {
		j := strings.Index(columnType, ")")
		if j > i {
			var n int
			for _, c := range columnType[i+1 : j] {
				if c >= '0' && c <= '9' {
					n = n*10 + int(c-'0')
				}
			}
			return n
		}
	}
	return 0
}

// ToCamelCase 将下划线名转为 PascalCase（类名等）。
func ToCamelCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '_' || r == '-' })
	if len(parts) == 0 {
		return s
	}
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		runes := []rune(strings.ToLower(p))
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	return b.String()
}

// ColumnNameToJavaField 对齐 Java StringUtils.toCamelCase：列名 → 小驼峰属性名。
func ColumnNameToJavaField(columnName string) string {
	return Uncapitalize(ToCamelCase(strings.ToLower(columnName)))
}

func Uncapitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func Capitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// NormalizeDottedPackage Java 包路径各段统一小写（pub.mgl.V2 → pub.mgl.v2）。
func NormalizeDottedPackage(pkg string) string {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" {
		return ""
	}
	parts := strings.Split(pkg, ".")
	for i, p := range parts {
		parts[i] = strings.ToLower(strings.TrimSpace(p))
	}
	return strings.Join(parts, ".")
}

func MergeJavaPackageName(packageName, moduleName string) string {
	packageName = NormalizeDottedPackage(packageName)
	moduleName = strings.ToLower(strings.TrimSpace(moduleName))
	if packageName == "" {
		return moduleName
	}
	if moduleName == "" {
		return packageName
	}
	dotted := "." + moduleName
	if strings.HasSuffix(packageName, dotted) {
		return packageName
	}
	last := packageName[strings.LastIndex(packageName, ".")+1:]
	if strings.EqualFold(last, moduleName) {
		return packageName
	}
	return NormalizeDottedPackage(packageName + dotted)
}

func alphaKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FrontendRelDir 前端 api/views 相对目录：模块 + 业务首段前缀 + 完整业务名（如 v2/vehicle/vehicleCars）。
// 业务仅一段、或首段与模块相同且仅两段时退化为 module/business（如 system/user、vehicle/vehicleCars）。
func FrontendRelDir(moduleName, businessName string) string {
	moduleName = strings.ToLower(strings.TrimSpace(moduleName))
	businessName = strings.TrimSpace(businessName)
	if businessName == "" {
		return moduleName
	}
	parts := camelSlugToParts(businessName)
	if len(parts) < 2 {
		return moduleName + "/" + businessName
	}
	prefix := strings.ToLower(parts[0])
	if strings.EqualFold(prefix, moduleName) && len(parts) == 2 {
		return moduleName + "/" + businessName
	}
	return moduleName + "/" + prefix + "/" + businessName
}

// BusinessPackageSegment 业务包段：小驼峰首词（vehicleCars → vehicle；去模块重复后取第一段）。
func BusinessPackageSegment(businessName, moduleName string) string {
	parts := camelSlugToParts(NormalizeBusinessSlug(businessName, moduleName))
	parts = stripModuleDupParts(parts, moduleName)
	if len(parts) == 0 {
		return alphaKey(NormalizeBusinessSlug(businessName, moduleName))
	}
	return strings.ToLower(parts[0])
}

// MergeJavaPackageWithBusiness 根包 + 模块 + 业务首段（如 pub.mgl.v2.vehicle）。
func MergeJavaPackageWithBusiness(packageName, moduleName, businessName string) string {
	pkg := MergeJavaPackageName(NormalizeDottedPackage(packageName), strings.ToLower(strings.TrimSpace(moduleName)))
	if seg := BusinessPackageSegment(businessName, moduleName); seg != "" {
		pkg = MergeJavaPackageName(pkg, seg)
	}
	return pkg
}

// TableGenNames 生成用模块名、业务名、完整 Java 包。
func TableGenNames(table *model.GenTable) (moduleName, businessName, javaPackage string) {
	rawPackage := NormalizeDottedPackage(table.PackageName)
	moduleName = ResolveModuleName(table)
	businessName = NormalizeBusinessSlug(table.BusinessName, moduleName)
	if businessName == "" {
		businessName = GetBusinessName(table.TableName, moduleName)
	}
	javaPackage = MergeJavaPackageWithBusiness(rawPackage, moduleName, businessName)
	return moduleName, businessName, javaPackage
}

// ResolveModuleName 模块名小写；误填为类名时回退包路径末段。
func ResolveModuleName(table *model.GenTable) string {
	mod := strings.ToLower(strings.TrimSpace(table.ModuleName))
	pkgMod := strings.ToLower(strings.TrimSpace(GetModuleName(NormalizeDottedPackage(table.PackageName))))
	cls := strings.ToLower(strings.TrimSpace(table.ClassName))
	if mod == "" {
		return pkgMod
	}
	if cls != "" && (mod == cls || mod == strings.ToLower(Uncapitalize(table.ClassName))) {
		if pkgMod != "" {
			return pkgMod
		}
	}
	return mod
}

// camelSlugToParts vehicleCars / VehicleCarsV2 → [vehicle, cars, v2]
func camelSlugToParts(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var parts []string
	var buf []rune
	flush := func() {
		if len(buf) == 0 {
			return
		}
		parts = append(parts, string(buf))
		buf = buf[:0]
	}
	for i, r := range s {
		if r == '_' || r == '-' {
			flush()
			continue
		}
		if unicode.IsUpper(r) && i > 0 && len(buf) > 0 {
			flush()
		}
		buf = append(buf, unicode.ToLower(r))
	}
	flush()
	return parts
}

// NormalizeBusinessSlug 规范化业务名小驼峰，并去掉与模块重复的段（含中间段）。
func NormalizeBusinessSlug(businessName, moduleName string) string {
	parts := camelSlugToParts(businessName)
	if len(parts) == 0 {
		return strings.ToLower(strings.TrimSpace(businessName))
	}
	return toLowerCamelSlug(stripModuleDupParts(parts, moduleName))
}

// BusinessNameToAPIPath REST 路径：/模块/vehicle/cars（不含模块重复段，全小写）。
func BusinessNameToAPIPath(businessName, moduleName string) string {
	parts := camelSlugToParts(businessName)
	if len(parts) == 0 {
		return ""
	}
	parts = stripModuleDupParts(parts, moduleName)
	for i := range parts {
		parts[i] = strings.ToLower(parts[i])
	}
	return strings.Join(parts, "/")
}

func GetPackagePrefix(packageName string) string {
	idx := strings.LastIndex(packageName, ".")
	if idx <= 0 {
		return packageName
	}
	return packageName[:idx]
}

func CamelToPath(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('/')
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func contains(arr []string, v string) bool {
	for _, x := range arr {
		if x == v {
			return true
		}
	}
	return false
}

func SetPkColumn(table *model.GenTable) {
	for i := range table.Columns {
		if table.Columns[i].IsPk == model.Require {
			c := table.Columns[i]
			table.PkColumn = &c
			return
		}
	}
	if len(table.Columns) > 0 {
		c := table.Columns[0]
		table.PkColumn = &c
	}
}
