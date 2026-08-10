package render

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

func capJavaField(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func parenIndex(comment string) int {
	return strings.Index(comment, "（")
}

func excelCommentLabel(comment string, idx int) string {
	if idx != -1 {
		return comment[:idx]
	}
	return comment
}

func sanitizeExcelComment(comment string) string {
	comment = strings.ReplaceAll(comment, "\r\n", " ")
	comment = strings.ReplaceAll(comment, "\n", " ")
	comment = strings.ReplaceAll(comment, "\r", " ")
	return comment
}

func validationGroups(col model.GenTableColumn) string {
	insert := col.IsInsert == model.Require
	edit := col.IsEdit == model.Require
	switch {
	case insert && edit:
		return "AddGroup.class, EditGroup.class"
	case insert:
		return "AddGroup.class"
	case edit:
		return "EditGroup.class"
	default:
		return ""
	}
}

func tsFieldType(col model.GenTableColumn) string {
	if strings.Contains(col.JavaField, "id") || strings.Contains(col.JavaField, "Id") {
		return "string | number;"
	}
	switch col.JavaType {
	case "Long", "Integer", "Double", "Float", "BigDecimal":
		return "number;"
	case "Boolean":
		return "boolean;"
	default:
		return "string;"
	}
}

func lastColumn(columns []model.GenTableColumn, index int) bool {
	return index >= len(columns)-1
}

func dictsNoSymbol(dicts string) string {
	return strings.ReplaceAll(dicts, "'", "")
}

func buildQueryWrapperLines(className string, columns []model.GenTableColumn) string {
	var b strings.Builder
	for _, col := range columns {
		if col.IsQuery == model.Require {
			attr := capJavaField(col.JavaField)
			mp := strings.ToLower(col.QueryType)
			if col.QueryType != "BETWEEN" {
				cond := fmt.Sprintf("bo.get%s() != null", attr)
				if col.JavaType == "String" {
					cond = fmt.Sprintf("StringUtils.isNotBlank(bo.get%s())", attr)
				}
				fmt.Fprintf(&b, "        lqw.%s(%s, %s::get%s, bo.get%s());\n", mp, cond, className, attr, attr)
			} else {
				fmt.Fprintf(&b, "        lqw.between(params.get(\"begin%s\") != null && params.get(\"end%s\") != null,\n", attr, attr)
				fmt.Fprintf(&b, "            %s::get%s ,params.get(\"begin%s\"), params.get(\"end%s\"));\n", className, attr, attr, attr)
			}
		}
		attr := capJavaField(col.JavaField)
		if col.IsPk == model.Require {
			fmt.Fprintf(&b, "        lqw.orderByAsc(%s::get%s);\n", className, attr)
		}
	}
	return b.String()
}

func templateFuncs() map[string]any {
	base := goFuncs()
	for k, v := range map[string]any{
		"capJavaField":           capJavaField,
		"parenIndex":             parenIndex,
		"excelCommentLabel":      excelCommentLabel,
		"sanitizeExcelComment":   sanitizeExcelComment,
		"validationGroups":       validationGroups,
		"tsFieldType":            tsFieldType,
		"buildQueryWrapperLines": buildQueryWrapperLines,
		"lastColumn":             lastColumn,
		"dictsNoSymbol":          dictsNoSymbol,
		"menuID": func(table *model.GenTable, i int) int64 {
			if table == nil || i < 0 || i >= len(table.MenuIDs) {
				return 0
			}
			return table.MenuIDs[i]
		},
	} {
		base[k] = v
	}
	return base
}
