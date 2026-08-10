// vm2tmpl 将内核 Velocity .vm 机械转写为 Go text/template .tmpl（生成物与 Velocity 对齐）。
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var rootVars = map[string]string{
	"packageName":      ".PackageName",
	"ClassName":        ".ClassName",
	"className":        ".ClassNameLower",
	"tableName":        ".TableName",
	"functionName":     ".FunctionName",
	"datetime":         ".Datetime",
	"moduleName":       ".ModuleName",
	"businessName":     ".BusinessName",
	"BusinessName":     ".BusinessNameCap",
	"api":              ".API",
	"basePackage":      ".BasePackage",
	"permissionPrefix": ".PermissionPrefix",
	"parentMenuId":     ".ParentMenuID",
	"treeCode":         ".TreeCode",
	"dicts":            ".Dicts",
	"pkColumn.javaType": ".PkColumn.JavaType",
	"pkColumn.javaField": ".PkColumn.JavaField",
	"pkColumn.columnName": ".PkColumn.ColumnName",
}

func main() {
	src := flagPath("src", "internal/render/templates/vm")
	dst := flagPath("dst", "internal/render/templates/go")
	if err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".vm") {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		out := filepath.Join(dst, strings.TrimSuffix(rel, ".vm")+".tmpl")
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		converted := convert(string(body))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return os.WriteFile(out, []byte(converted), 0o644)
	}); err != nil {
		fmt.Fprintf(os.Stderr, "vm2tmpl: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("ok:", dst)
}

func flagPath(name, def string) string {
	for i, a := range os.Args[1:] {
		if a == "-"+name && i+2 < len(os.Args) {
			return os.Args[i+2]
		}
	}
	if v := os.Getenv(strings.ToUpper(name)); v != "" {
		return v
	}
	return def
}

func convert(src string) string {
	s := src
	s = strings.ReplaceAll(s, "#foreach ($column in $columns)", "{{range .Columns}}")
	s = strings.ReplaceAll(s, "#foreach($column in $columns)", "{{range .Columns}}")
	s = strings.ReplaceAll(s, "#foreach ($import in $importList)", "{{range .ImportList}}")
	s = strings.ReplaceAll(s, "#foreach ($import in $importList)", "{{range .ImportList}}")
	s = strings.ReplaceAll(s, "#foreach($column in $columns)", "{{range .Columns}}")

	repl := []struct{ old, new string }{
		{`#if(!$table.isSuperColumn($column.javaField)`, `{{if not (isSuperColumn $.Table .JavaField)}}`},
		{`#if(!$table.isSuperColumn($column.javaField) && ($column.query || $column.insert || $column.edit))`, `{{if and (not (isSuperColumn $.Table .JavaField)) (or .Query .Insert .Edit)}}`},
		{`#if($column.list)`, `{{if .List}}`},
		{`#if($column.query)`, `{{if .Query}}`},
		{`#if($column.insert)`, `{{if .Insert}}`},
		{`#if($column.edit)`, `{{if .Edit}}`},
		{`#if($column.insert || $column.edit)`, `{{if or .Insert .Edit}}`},
		{`#if($column.required)`, `{{if .Required}}`},
		{`#if($column.isPk==1)`, `{{if .Pk}}`},
		{`#if($column.javaField=='tenantCode')`, `{{if eq .JavaField "tenantCode"}}`},
		{`#if($column.javaField=='delFlag')`, `{{if eq .JavaField "delFlag"}}`},
		{`#if($column.javaField=='version')`, `{{if eq .JavaField "version"}}`},
		{`#if($column.htmlType == "imageUpload")`, `{{if eq .HTMLType "imageUpload"}}`},
		{`#if($column.javaType == 'String')`, `{{if eq .JavaType "String"}}`},
		{`#if($queryType != 'BETWEEN')`, `{{if ne .QueryType "BETWEEN"}}`},
		{`#if($table.crud)`, `{{if crud .Table}}`},
		{`#elseif($table.tree)`, `{{else if tree .Table}}`},
		{`#if ($table.tree)`, `{{if tree .Table}}`},
		{`#if(!${treeCode})`, `{{if not .TreeCode}}`},
		{`#elseif`, `{{else if}}`},
		{`#else`, `{{else}}`},
		{`#end`, `{{end}}`},
	}
	for _, r := range repl {
		s = strings.ReplaceAll(s, r.old, r.new)
	}

	// ${var}
	reDollar := regexp.MustCompile(`\$\{([a-zA-Z0-9_.]+)\}`)
	s = reDollar.ReplaceAllStringFunc(s, func(m string) string {
		key := m[2 : len(m)-1]
		if v, ok := rootVars[key]; ok {
			return "{{" + strings.TrimPrefix(v, ".") + "}}"
		}
		if strings.HasPrefix(key, "column.") {
			return "{{." + strings.TrimPrefix(key, "column.") + "}}"
		}
		return m
	})

	// $column.xxx in column loop
	reCol := regexp.MustCompile(`\$column\.([a-zA-Z0-9_]+)`)
	s = reCol.ReplaceAllString(s, `{{.$1}}`)

	// $table.menuIds[n]
	reMenu := regexp.MustCompile(`\$table\.menuIds\[(\d+)\]`)
	s = reMenu.ReplaceAllString(s, `{{menuID .Table $1}}`)

	// $table.xxx
	s = strings.ReplaceAll(s, "$table.crud", "")
	s = strings.ReplaceAll(s, "$table.tree", "")

	// remaining $var
	reRoot := regexp.MustCompile(`\$([a-zA-Z][a-zA-Z0-9_]*)`)
	s = reRoot.ReplaceAllStringFunc(s, func(m string) string {
		key := m[1:]
		if v, ok := rootVars[key]; ok {
			return "{{" + strings.TrimPrefix(v, ".") + "}}"
		}
		return m
	})

	// Velocity 无解析字面量：#[[$modal]]# -> $modal
	reVelLiteral := regexp.MustCompile(`#\[\[([^\]]+)\]\]#`)
	s = reVelLiteral.ReplaceAllString(s, "$1")

	// strip velocity #set / ## lines — serviceImpl 等复杂块由手写 tmpl 覆盖
	s = regexp.MustCompile(`(?m)^#set\([^)]*\)\s*\n`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`(?m)^##.*\n`).ReplaceAllString(s, "")

	// types.ts indexOf branches → tsFieldType
	s = regexp.MustCompile(`(?s)\{\{\.JavaField\}\}:#if\(\{\{\.JavaField\}\}\.indexOf\("id"\)[^\n]*\n[^\n]*\n[^\n]*\n[^\n]*\n\s*#end`).ReplaceAllString(s, "{{.JavaField}}: {{tsFieldType .}}")

	return s
}
