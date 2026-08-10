package render

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"text/template"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

type GoEngine struct {
	mu    sync.Mutex
	cache map[string]*template.Template
}

func NewGoEngine() *GoEngine {
	return &GoEngine{cache: make(map[string]*template.Template)}
}

func (g *GoEngine) RenderTemplate(templatePath string, ctx *gen.RenderContext) (string, error) {
	return g.RenderTemplateWithReader(templatePath, ctx, nil)
}

func (g *GoEngine) RenderTemplateWithReader(templatePath string, ctx *gen.RenderContext, reader ContentReader) (string, error) {
	tpl, err := g.getTemplate(templatePath, reader)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, NewGoData(ctx)); err != nil {
		return "", fmt.Errorf("execute %s: %w", templatePath, err)
	}
	return postProcessTemplateOutput(buf.String()), nil
}

// postProcessTemplateOutput 修正 Go 模板输出（空行、Velocity 字面量转义残留）。
func postProcessTemplateOutput(s string) string {
	s = unwrapVelocityLiterals(s)
	return compressExcessiveBlankLines(s)
}

// unwrapVelocityLiterals 将 Velocity 无解析块 #[[...]]# 还原为字面量（Go 模板不处理该语法）。
func unwrapVelocityLiterals(s string) string {
	for {
		i := strings.Index(s, "#[[")
		if i < 0 {
			return s
		}
		j := strings.Index(s[i+3:], "]]#")
		if j < 0 {
			return s
		}
		j += i + 3
		s = s[:i] + s[i+3:j] + s[j+3:]
	}
}

// compressExcessiveBlankLines 去掉 Go 模板分支未命中时留下的空行（对齐 Velocity 输出）。
// range/if 未命中时仍会输出仅含缩进的行，需先剔除再压缩连续空行。
func compressExcessiveBlankLines(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if len(line) > 0 && strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, line)
	}
	s = strings.Join(out, "\n")
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return s
}

func (g *GoEngine) RenderAll(table *model.GenTable, dbKind string) (map[string]string, error) {
	gen.SetPkColumn(table)
	if len(table.MenuIDs) == 0 {
		table.MenuIDs = gen.NewMenuIDs(6)
	}
	ctx := gen.PrepareContext(table)
	engine := gen.NormalizeTemplateEngine(table.TemplateEngine)
	out := make(map[string]string, 16)
	for _, tpl := range gen.TemplateList(engine, table.TplCategory, dbKind) {
		s, err := g.RenderTemplate(tpl, ctx)
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", tpl, err)
		}
		out[tpl] = s
	}
	return out, nil
}

func (g *GoEngine) getTemplate(templatePath string, reader ContentReader) (*template.Template, error) {
	cacheKey := templatePath
	if reader != nil {
		cacheKey = templatePath + "#custom"
	}
	g.mu.Lock()
	if t, ok := g.cache[cacheKey]; ok {
		g.mu.Unlock()
		return t, nil
	}
	g.mu.Unlock()

	read := reader
	if read == nil {
		read = EmbeddedContentReader
	}
	data, err := read(templatePath)
	if err != nil {
		return nil, fmt.Errorf("read template %s: %w", templatePath, err)
	}
	tpl, err := template.New(templatePath).Funcs(templateFuncs()).Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", templatePath, err)
	}
	g.mu.Lock()
	g.cache[cacheKey] = tpl
	g.mu.Unlock()
	return tpl, nil
}
