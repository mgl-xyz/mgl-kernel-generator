#!/usr/bin/env python3
import re
import sys
from pathlib import Path

path = Path(sys.argv[1])
text = path.read_text()

text = re.sub(r'#if\(\{\{\$column\.HTMLType\}\} == "input"\)', '{{if eq $column.HTMLType "input"}}', text)
text = re.sub(
    r'\{\{else if\}\}\(\{\{\$column\.HTMLType\}\} == "([^"]+)"\)',
    r'{{else if eq $column.HTMLType "\1"}}',
    text,
)
text = re.sub(
    r'\{\{else if\}\}\(\{\{\$column\.HTMLType\}\} == "select" && "" != \$dictType\)',
    '{{else if and (eq $column.HTMLType "select") (ne $dictType "")}}',
    text,
)
text = re.sub(
    r'\{\{else if\}\}\(\{\{\$column\.HTMLType\}\} == "select" && \$dictType\)',
    '{{else if and (eq $column.HTMLType "select") $dictType}}',
    text,
)
text = re.sub(
    r'\{\{else if\}\}\(\{\{\$column\.HTMLType\}\} == "checkbox" && "" != \$dictType\)',
    '{{else if and (eq $column.HTMLType "checkbox") (ne $dictType "")}}',
    text,
)
text = re.sub(
    r'\{\{else if\}\}\(\{\{\$column\.HTMLType\}\} == "checkbox" && \$dictType\)',
    '{{else if and (eq $column.HTMLType "checkbox") $dictType}}',
    text,
)
text = re.sub(
    r'\{\{else if\}\}\(\{\{\$column\.HTMLType\}\} == "radio" && "" != \$dictType\)',
    '{{else if and (eq $column.HTMLType "radio") (ne $dictType "")}}',
    text,
)
text = re.sub(
    r'\{\{else if\}\}\(\{\{\$column\.HTMLType\}\} == "radio" && \$dictType\)',
    '{{else if and (eq $column.HTMLType "radio") $dictType}}',
    text,
)
text = re.sub(
    r'#if\(\{\{\$column\.JavaType\}\} == "Integer" \|\| \{\{\$column\.JavaType\}\} == "Long"\)',
    '{{if or (eq $column.JavaType "Integer") (eq $column.JavaType "Long")}}',
    text,
)
text = re.sub(
    r'#if\(\{\{\$column\.HTMLType\}\} == "datetime" && \{\{\$column\.QueryType\}\} == "BETWEEN"\)',
    '{{if and (eq $column.HTMLType "datetime") (eq $column.QueryType "BETWEEN")}}',
    text,
)
text = re.sub(
    r'#if\(\{\{\$column\.HTMLType\}\} != "datetime" \|\| \{\{\$column\.QueryType\}\} != "BETWEEN"\)',
    '{{if or (ne $column.HTMLType "datetime") (ne $column.QueryType "BETWEEN")}}',
    text,
)
text = re.sub(r"#set\(\$dictsNoSymbol=\$dicts\.replace\(\"'\", \"\"\)\)\n", "", text)
text = re.sub(
    r'#if\(\$foreach\.count != \$columns\.size\(\)\),#end',
    '{{if not (lastColumn $.Columns $index)}},{{end}}',
    text,
)
text = re.sub(
    r'#if\(\{\{\$column\.HTMLType\}\} == "select" \|\| \{\{\$column\.HTMLType\}\} == "radio"\)"change"\{\{else\}\}"blur"\{\{end\}\}',
    '{{if or (eq $column.HTMLType "select") (eq $column.HTMLType "radio")}}"change"{{else}}"blur"{{end}}',
    text,
)
text = text.replace('$comment不能为空', '{{$comment}}不能为空')
text = re.sub(
    r'<span>\{\{ parseTime\(scope\.row\.\{\{\$column\.JavaField\}\}, \'\{y\}-\{m\}-\{d\}\'\) \}\}</span>',
    r'<span>{{"{{"}} parseTime(scope.row.{{$column.JavaField}}, \'{y}-{m}-{d}\') {{"}}"}}</span>',
    text,
)
text = text.replace('>{{dict.label}}</el-radio>', '>{{"{{"}}dict.label{{"}}"}}</el-radio>')
text = text.replace('                {{dict.label}}', '                {{"{{"}}dict.label{{"}}"}}')

path.write_text(text)
print("fixed", path)
