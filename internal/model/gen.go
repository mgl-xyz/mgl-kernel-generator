package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const (
	TplCRUD = "crud"
	TplTree = "tree"

	Require = "1"
)

// GenTable 对齐 t_gen_table / TGenTable。
type GenTable struct {
	TableID         int64            `json:"tableId,string"`
	DataName        string           `json:"dataName"`
	TableName       string           `json:"tableName"`
	TableComment    string           `json:"tableComment"`
	SubTableName    string           `json:"subTableName,omitempty"`
	SubTableFkName  string           `json:"subTableFkName,omitempty"`
	ClassName       string           `json:"className"`
	TplCategory     string           `json:"tplCategory"`
	PackageName     string           `json:"packageName"`
	ModuleName      string           `json:"moduleName"`
	BusinessName    string           `json:"businessName"`
	FunctionName    string           `json:"functionName"`
	FunctionAuthor  string           `json:"functionAuthor"`
	GenType         string           `json:"genType"`
	TemplateEngine  string           `json:"templateEngine"`
	TemplateSetID   int64            `json:"templateSetId,string"`
	GenPath         string           `json:"genPath"`
	Options         string           `json:"options"`
	Remark          string           `json:"remark,omitempty"`
	CreateTime      *time.Time       `json:"createTime,omitempty"`
	UpdateTime      *time.Time       `json:"updateTime,omitempty"`
	PkColumn        *GenTableColumn  `json:"pkColumn,omitempty"`
	Columns         []GenTableColumn `json:"columns,omitempty"`
	TreeCode        string           `json:"treeCode,omitempty"`
	TreeParentCode  string           `json:"treeParentCode,omitempty"`
	TreeName        string           `json:"treeName,omitempty"`
	MenuIDs         []int64          `json:"menuIds,omitempty"`
	ParentMenuID    string           `json:"parentMenuId,omitempty"`
	ParentMenuName  string           `json:"parentMenuName,omitempty"`
	Params          map[string]any   `json:"params,omitempty"`
}

func (t *GenTable) IsTree() bool  { return t.TplCategory == TplTree }
func (t *GenTable) IsCrud() bool  { return t.TplCategory == TplCRUD }
func (t *GenTable) Tree() bool    { return t.IsTree() }
func (t *GenTable) Crud() bool    { return t.IsCrud() }

func (t *GenTable) IsSuperColumn(javaField string) bool {
	for _, f := range baseEntityFields {
		if strings.EqualFold(javaField, f) {
			return true
		}
	}
	return false
}

var baseEntityFields = []string{
	"createDept", "createBy", "createTime", "updateBy", "updateTime", "tenantId", "tenantCode",
	// MGL BizBase* 审计字段（继承基类，domain 不重复生成）
	"creatorId", "creatorName", "createMac", "editorId", "editorName", "editTime", "editMac",
}

// GenTableColumn 对齐 t_gen_table_column / TGenTableColumn。
type GenTableColumn struct {
	ColumnID      int64      `json:"columnId,string,omitempty"`
	TableID       int64      `json:"tableId,string,omitempty"`
	ColumnName    string     `json:"columnName"`
	ColumnComment string     `json:"columnComment"`
	ColumnType    string     `json:"columnType"`
	JavaType      string     `json:"javaType"`
	JavaField     string     `json:"javaField"`
	IsPk          string     `json:"isPk"`
	IsIncrement   string     `json:"isIncrement"`
	IsRequired    string     `json:"isRequired"`
	IsInsert      string     `json:"isInsert"`
	IsEdit        string     `json:"isEdit"`
	IsList        string     `json:"isList"`
	IsQuery       string     `json:"isQuery"`
	QueryType     string     `json:"queryType"`
	HTMLType      string     `json:"htmlType"`
	DictType      string     `json:"dictType"`
	Sort          int        `json:"sort"`
	CreateTime    *time.Time `json:"createTime,omitempty"`
	UpdateTime    *time.Time `json:"updateTime,omitempty"`
}

func (c GenTableColumn) GetCapJavaField() string {
	if c.JavaField == "" {
		return ""
	}
	return strings.ToUpper(c.JavaField[:1]) + c.JavaField[1:]
}
func (c GenTableColumn) CapJavaField() string { return c.GetCapJavaField() }

func (c GenTableColumn) Pk() bool        { return c.IsPk == Require }
func (c GenTableColumn) Increment() bool { return c.IsIncrement == Require }
func (c GenTableColumn) Required() bool  { return c.IsRequired == Require }
func (c GenTableColumn) Insert() bool    { return c.IsInsert == Require }
func (c GenTableColumn) Edit() bool      { return c.IsEdit == Require }
func (c GenTableColumn) List() bool      { return c.IsList == Require }
func (c GenTableColumn) Query() bool     { return c.IsQuery == Require }

func (c GenTableColumn) IsSuperColumn() bool {
	return strings.EqualFold(c.JavaField, "createBy") ||
		strings.EqualFold(c.JavaField, "createTime") ||
		strings.EqualFold(c.JavaField, "updateBy") ||
		strings.EqualFold(c.JavaField, "updateTime") ||
		strings.EqualFold(c.JavaField, "parentName") ||
		strings.EqualFold(c.JavaField, "parentId")
}

func (c GenTableColumn) UsableColumn() bool {
	return strings.EqualFold(c.JavaField, "parentId") ||
		strings.EqualFold(c.JavaField, "orderNum") ||
		strings.EqualFold(c.JavaField, "remark")
}

func (c GenTableColumn) ReadConverterExp() string {
	remarks := substringBetween(c.ColumnComment, "（", "）")
	if remarks != "" {
		var parts []string
		for _, value := range strings.Fields(remarks) {
			if value == "" {
				continue
			}
			r := []rune(value)
			if len(r) < 2 {
				continue
			}
			parts = append(parts, string(r[0])+"="+string(r[1:]))
		}
		if len(parts) > 0 {
			return strings.Join(parts, ",")
		}
	}
	return c.ColumnComment
}

func substringBetween(s, start, end string) string {
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	i += len(start)
	j := strings.Index(s[i:], end)
	if j < 0 {
		return ""
	}
	return s[i : i+j]
}

// TableOptions 解析 options JSON。
type TableOptions struct {
	TreeCode       string `json:"treeCode"`
	TreeParentCode string `json:"treeParentCode"`
	TreeName       string `json:"treeName"`
	ParentMenuID   any    `json:"parentMenuId"`
	ParentMenuName string `json:"parentMenuName"`
}

func ParseOptions(raw string) TableOptions {
	if raw == "" {
		return TableOptions{}
	}
	var o TableOptions
	_ = json.Unmarshal([]byte(raw), &o)
	return o
}

func (t *GenTable) ApplyOptionsFromJSON() {
	o := ParseOptions(t.Options)
	t.TreeCode = o.TreeCode
	t.TreeParentCode = o.TreeParentCode
	t.TreeName = o.TreeName
	if o.ParentMenuID != nil {
		t.ParentMenuID = fmt.Sprint(o.ParentMenuID)
	}
	t.ParentMenuName = o.ParentMenuName
}

func (t *GenTable) MergeParamsToOptions() {
	if t.Params == nil {
		return
	}
	b, _ := json.Marshal(t.Params)
	t.Options = string(b)
}
