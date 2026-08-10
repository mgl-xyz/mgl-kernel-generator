#!/usr/bin/env python3
"""将 index.vue.vm / index-tree.vue.vm 转为 Go text/template。"""
import re
import sys
from pathlib import Path

REPL = [
    (r"#foreach\(\$column in \$columns\)", "{{range .Columns}}"),
    (r"#set\(\$dictType=\$column\.dictType\)", "{{$dictType := $column.DictType}}"),
    (r"#set\(\$AttrName=\$column\.javaField\.substring\(0,1\)\.toUpperCase\(\) \+ \$\{column\.javaField\.substring\(1\)\}\)",
     "{{$AttrName := capJavaField $column.JavaField}}"),
    (r"#set\(\$javaField=\$column\.javaField\)", ""),
    (r"#set\(\$parentheseIndex=\$column\.columnComment\.indexOf\(\"（\"\)\)",
     "{{$parentheseIndex := parenIndex $column.ColumnComment}}"),
    (r"#if\(\$parentheseIndex != -1\)\s*\n#set\(\$comment=\$column\.columnComment\.substring\(0, \$parentheseIndex\)\)\s*\n#else\s*\n#set\(\$comment=\$column\.columnComment\)\s*\n#end",
     "{{$comment := excelCommentLabel $column.ColumnComment $parentheseIndex}}"),
    (r"#if\(\$column\.query\)", "{{if $column.Query}}"),
    (r"#if\(\$column\.list\)", "{{if $column.List}}"),
    (r"#if\(\$column\.insert\)", "{{if $column.Insert}}"),
    (r"#if\(\$column\.edit\)", "{{if $column.Edit}}"),
    (r"#if\(\$column\.pk\)", "{{if $column.Pk}}"),
    (r"#if\(\$column\.required\)", "{{if $column.Required}}"),
    (r"#elseif", "{{else if}}"),
    (r"#else", "{{else}}"),
    (r"#end", "{{end}}"),
    (r"\$\{comment\}", "{{$comment}}"),
    (r"\$\{javaField\}", "{{.JavaField}}"),
    (r"\$\{dictType\}", "{{$dictType}}"),
    (r"\$\{AttrName\}", "{{$AttrName}}"),
    (r"\$column\.javaField", "{{$column.JavaField}}"),
    (r"\$column\.javaType", "{{$column.JavaType}}"),
    (r"\$column\.dictType", "{{$column.DictType}}"),
    (r"\$column\.htmlType", "{{$column.HTMLType}}"),
    (r"\$column\.queryType", "{{$column.QueryType}}"),
    (r"\$column\.columnComment", "{{$column.ColumnComment}}"),
    (r"\$\{column\.javaField\}", "{{.JavaField}}"),
    (r"\$\{field\}", "{{.JavaField}}"),
    (r"\$\{column\.dictType\}", "{{.DictType}}"),
    (r"#set\(\$field=\$column\.javaField\)", ""),
    (r"#if\(\(\$column\.insert \|\| \$column\.edit\) && !\$column\.pk\)",
     "{{if and (or $column.Insert $column.Edit) (not $column.Pk)}}"),
    (r'#if\(\$column\.htmlType == "input"\)', '{{if eq $column.HTMLType "input"}}'),
    (r'#elseif\(\$column\.htmlType == "imageUpload"\)', '{{else if eq $column.HTMLType "imageUpload"}}'),
    (r'#elseif\(\$column\.htmlType == "fileUpload"\)', '{{else if eq $column.HTMLType "fileUpload"}}'),
    (r'#elseif\(\$column\.htmlType == "editor"\)', '{{else if eq $column.HTMLType "editor"}}'),
    (r'#elseif\(\$column\.htmlType == "select" && "" != \$dictType\)',
     '{{else if and (eq $column.HTMLType "select") (ne $dictType "")}}'),
    (r'#elseif\(\$column\.htmlType == "select" && \$dictType\)',
     '{{else if and (eq $column.HTMLType "select") $dictType}}'),
    (r'#if\(\$column\.javaType == "Integer" \|\| \$column\.javaType == "Long"\)',
     '{{if or (eq $column.JavaType "Integer") (eq $column.JavaType "Long")}}'),
    (r'#elseif\(\$column\.htmlType == "checkbox" && "" != \$dictType\)',
     '{{else if and (eq $column.HTMLType "checkbox") (ne $dictType "")}}'),
    (r'#elseif\(\$column\.htmlType == "checkbox" && \$dictType\)',
     '{{else if and (eq $column.HTMLType "checkbox") $dictType}}'),
    (r'#elseif\(\$column\.htmlType == "radio" && "" != \$dictType\)',
     '{{else if and (eq $column.HTMLType "radio") (ne $dictType "")}}'),
    (r'#elseif\(\$column\.htmlType == "radio" && \$dictType\)',
     '{{else if and (eq $column.HTMLType "radio") $dictType}}'),
    (r'#elseif\(\$column\.htmlType == "textarea"\)', '{{else if eq $column.HTMLType "textarea"}}'),
    (r'#elseif\(\$column\.htmlType == "datetime"\)', '{{else if eq $column.HTMLType "datetime"}}'),
    (r'\$\{businessName\}List', '{{.BusinessName}}List'),
    (r'\$\{businessName\}FormRef', '{{.BusinessName}}FormRef'),
    (r"\$\{packageName\}", "{{.PackageName}}"),
    (r"\$\{ClassName\}", "{{.ClassName}}"),
    (r"\$\{className\}", "{{.ClassNameLower}}"),
    (r"\$\{functionName\}", "{{.FunctionName}}"),
    (r"\$\{moduleName\}", "{{.ModuleName}}"),
    (r"\$\{businessName\}", "{{.BusinessName}}"),
    (r"\$\{BusinessName\}", "{{.BusinessNameCap}}"),
    (r"\$\{api\}", "{{.API}}"),
    (r"\$\{permissionPrefix\}", "{{.PermissionPrefix}}"),
    (r"\$\{pkColumn\.javaField\}", "{{.PkColumn.JavaField}}"),
    (r"\$\{pkColumn\.javaType\}", "{{.PkColumn.JavaType}}"),
    (r"\$\{parentMenuId\}", "{{.ParentMenuID}}"),
    (r"\$\{datetime\}", "{{.Datetime}}"),
    (r"\$\{expandColumn\}", "{{.ExpandColumn}}"),
    (r"\$\{treeCode\}", "{{.TreeCode}}"),
    (r"\$\{treeParentCode\}", "{{.TreeParentCode}}"),
    (r"\$\{treeName\}", "{{.TreeName}}"),
    (r"\$\{dicts\}", "{{.Dicts}}"),
]

COND = [
    (r'#if\(\$column\.htmlType == "input" \|\| \$column\.htmlType == "textarea"\)',
     '{{if or (eq $column.HTMLType "input") (eq $column.HTMLType "textarea")}}'),
    (r'#elseif\(\(\$column\.htmlType == "select" \|\| \$column\.htmlType == "radio"\) && "" != \$dictType\)',
     '{{else if and (or (eq $column.HTMLType "select") (eq $column.HTMLType "radio")) (ne $dictType "")}}'),
    (r'#elseif\(\(\$column\.htmlType == "select" \|\| \$column\.htmlType == "radio"\) && \$dictType\)',
     '{{else if and (or (eq $column.HTMLType "select") (eq $column.HTMLType "radio")) $dictType}}'),
    (r'#elseif\(\$column\.htmlType == "datetime" && \$column\.queryType != "BETWEEN"\)',
     '{{else if and (eq $column.HTMLType "datetime") (ne $column.QueryType "BETWEEN")}}'),
    (r'#elseif\(\$column\.htmlType == "datetime" && \$column\.queryType == "BETWEEN"\)',
     '{{else if and (eq $column.HTMLType "datetime") (eq $column.QueryType "BETWEEN")}}'),
    (r'#elseif\(\$column\.list && \$column\.htmlType == "datetime"\)',
     '{{else if and $column.List (eq $column.HTMLType "datetime")}}'),
    (r'#elseif\(\$column\.list && \$column\.htmlType == "imageUpload"\)',
     '{{else if and $column.List (eq $column.HTMLType "imageUpload")}}'),
    (r'#elseif\(\$column\.list && \$column\.dictType && "" != \$column\.dictType\)',
     '{{else if and $column.List $column.DictType (ne $column.DictType "")}}'),
    (r'#elseif\(\$column\.list && "" != \$javaField\)',
     '{{else if and $column.List (ne $column.JavaField "")}}'),
    (r'#if\(\$column\.htmlType == "checkbox"\)', '{{if eq $column.HTMLType "checkbox"}}'),
    (r'v-if="\$\{column\.list\}"', '{{if .List}}'),
]


def convert(text: str) -> str:
    for pat, rep in COND:
        text = re.sub(pat, rep, text)
    for pat, rep in REPL:
        text = re.sub(pat, rep, text)
    text = re.sub(r"#set\([^)]+\)\s*\n", "", text)
    text = re.sub(r"^##.*\n", "", text, flags=re.M)
    text = re.sub(r"#foreach \(\$column in \$columns\)", "{{range .Columns}}", text)
    text = re.sub(r"#if\(\{\{\.HTMLType\}\} == \"([^\"]+)\"\)", r'{{if eq .HTMLType "\1"}}', text)
    text = re.sub(
        r"#if\(\{\{\.JavaType\}\} == \"Integer\" \|\| \{\{\.JavaType\}\} == \"Long\"\)",
        '{{if or (eq .JavaType "Integer") (eq .JavaType "Long")}}',
        text,
    )
    text = re.sub(
        r"#if\(\{\{\.HTMLType\}\} == \"datetime\" && \{\{\.QueryType\}\} == \"BETWEEN\"\)",
        '{{if and (eq .HTMLType "datetime") (eq .QueryType "BETWEEN")}}',
        text,
    )
    text = re.sub(
        r"#if\(\{\{\.HTMLType\}\} != \"datetime\" \|\| \{\{\.QueryType\}\} != \"BETWEEN\"\)",
        '{{if or (ne .HTMLType "datetime") (ne .QueryType "BETWEEN")}}',
        text,
    )
    text = re.sub(r"#if\(\{\{\.Dicts\}\} != ''\)", '{{if ne .Dicts ""}}', text)
    text = re.sub(r"#if\(\$column\.insert \|\| \$column\.edit\)", "{{if or .Insert .Edit}}", text)
    text = re.sub(
        r"#if\(\$foreach\.count != \$columns\.size\(\)\),#end",
        "{{if not (lastColumn $.Columns $index)}},{{end}}",
        text,
    )
    text = re.sub(r"#foreach \(\$column in \$columns\)", "{{range $index, $column := .Columns}}", text)
    text = text.replace("{{range .Columns}}", "{{range $index, $column := .Columns}}")
    text = text.replace("{{if .Query}}", "{{if $column.Query}}")
    text = text.replace("{{if .List}}", "{{if $column.List}}")
    text = text.replace("{{if .Insert}}", "{{if $column.Insert}}")
    text = text.replace("{{if .Edit}}", "{{if $column.Edit}}")
    text = text.replace("{{if .Pk}}", "{{if $column.Pk}}")
    text = text.replace("{{if .Required}}", "{{if $column.Required}}")
    text = text.replace("{{if not .Pk}}", "{{if not $column.Pk}}")
    text = text.replace("{{if or .Insert .Edit}}", "{{if or $column.Insert $column.Edit}}")
    text = text.replace("{{if and (or .Insert .Edit) (not .Pk)}}", "{{if and (or $column.Insert $column.Edit) (not $column.Pk)}}")
    # field refs inside column loop use $column
    for fld in ("JavaField", "JavaType", "DictType", "HTMLType", "QueryType", "ColumnComment"):
        text = text.replace("{{."+fld+"}}", "{{$column."+fld+"}}")
    text = text.replace("{{$dictType := .DictType}}", "{{$dictType := $column.DictType}}")
    text = text.replace("{{$AttrName := capJavaField .JavaField}}", "{{$AttrName := capJavaField $column.JavaField}}")
    text = text.replace("{{$parentheseIndex := parenIndex .ColumnComment}}", "{{$parentheseIndex := parenIndex $column.ColumnComment}}")
    text = text.replace("{{$comment := excelCommentLabel .ColumnComment $parentheseIndex}}", "{{$comment := excelCommentLabel $column.ColumnComment $parentheseIndex}}")
    text = re.sub(
        r'#if\(\$column\.htmlType == "select" \|\| \$column\.htmlType == "radio"\)"change"#else"blur"#end',
        '{{if or (eq .HTMLType "select") (eq .HTMLType "radio")}}"change"{{else}}"blur"{{end}}',
        text,
    )
    text = re.sub(r"#break", "{{break}}", text)
    text = re.sub(r"\$\{dictsNoSymbol\}", "{{dictsNoSymbol .Dicts}}", text)
    text = re.sub(r"list\$\{BusinessName\}", "list{{.BusinessNameCap}}", text)
    text = re.sub(r"get\$\{BusinessName\}", "get{{.BusinessNameCap}}", text)
    text = re.sub(r"del\$\{BusinessName\}", "del{{.BusinessNameCap}}", text)
    text = re.sub(r"add\$\{BusinessName\}", "add{{.BusinessNameCap}}", text)
    text = re.sub(r"update\$\{BusinessName\}", "update{{.BusinessNameCap}}", text)
    return text


def main():
    src_root = Path(sys.argv[1])
    dst_root = Path(sys.argv[2])
    for name in ("index.vue.vm", "index-tree.vue.vm"):
        src = src_root / "vue" / name
        dst = dst_root / "vue" / name.replace(".vm", ".tmpl")
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_text(convert(src.read_text()), encoding="utf-8")
        print("wrote", dst)


if __name__ == "__main__":
    main()
