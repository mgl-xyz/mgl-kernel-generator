package render

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

//go:embed templates/**
var templateFS embed.FS

type templateRenderer interface {
	RenderTemplate(templatePath string, ctx *gen.RenderContext) (string, error)
}

// Engine 使用 Go text/template（.tmpl），内容由内核 .vm 等价转写。
type Engine struct {
	goEng *GoEngine
}

func NewEngine() (*Engine, error) {
	return &Engine{goEng: NewGoEngine()}, nil
}

func (e *Engine) pick(_ *model.GenTable) templateRenderer {
	return e.goEng
}

func (e *Engine) RenderTemplate(templatePath string, table *model.GenTable, ctx *gen.RenderContext) (string, error) {
	return e.pick(table).RenderTemplate(templatePath, ctx)
}

func (e *Engine) RenderTemplateWithReader(templatePath string, ctx *gen.RenderContext, reader ContentReader) (string, error) {
	return e.goEng.RenderTemplateWithReader(templatePath, ctx, reader)
}

func (e *Engine) RenderAll(table *model.GenTable, dbKind string, exportOpts gen.ExportOptions, reader ContentReader) (map[string]string, error) {
	gen.SetPkColumn(table)
	if len(table.MenuIDs) == 0 {
		table.MenuIDs = gen.NewMenuIDs(6)
	}
	ctx := gen.PrepareContext(table)
	engine := gen.NormalizeTemplateEngine(table.TemplateEngine)
	out := make(map[string]string, 16)
	for _, tpl := range gen.ResolveTemplates(engine, table.TplCategory, dbKind, exportOpts) {
		s, err := e.goEng.RenderTemplateWithReader(tpl, ctx, reader)
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", tpl, err)
		}
		out[tpl] = s
	}
	return out, nil
}

// ListGoTemplates 列出内嵌 Go 模板。
func ListGoTemplates() ([]string, error) {
	return listTemplatesUnder("templates/go")
}

func listTemplatesUnder(prefix string) ([]string, error) {
	var names []string
	err := fs.WalkDir(templateFS, prefix, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		names = append(names, strings.TrimPrefix(path, "templates/"))
		return nil
	})
	return names, err
}
