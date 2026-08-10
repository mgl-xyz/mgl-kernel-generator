//go:build ignore

package render

import (
	"fmt"
	"io/fs"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// VMEngine 使用 velty 渲染 templates/vm/**/*.vm。
type VMEngine struct {
	velty *VeltyRenderer
}

func NewVMEngine() (*VMEngine, error) {
	v, err := NewVeltyRenderer()
	if err != nil {
		return nil, err
	}
	return &VMEngine{velty: v}, nil
}

func (e *VMEngine) RenderTemplate(templatePath string, ctx *gen.RenderContext) (string, error) {
	data, err := fs.ReadFile(templateFS, "templates/"+templatePath)
	if err != nil {
		return "", fmt.Errorf("read template %s: %w", templatePath, err)
	}
	out, err := e.velty.Render(string(data), ctx)
	if err != nil {
		return "", fmt.Errorf("render %s: %w", templatePath, err)
	}
	return out, nil
}

func (e *VMEngine) RenderAll(table *model.GenTable, dbKind string) (map[string]string, error) {
	gen.SetPkColumn(table)
	if len(table.MenuIDs) == 0 {
		table.MenuIDs = gen.NewMenuIDs(6)
	}
	rctx := gen.PrepareContext(table)
	engine := gen.NormalizeTemplateEngine(table.TemplateEngine)
	out := make(map[string]string, 16)
	for _, tpl := range gen.TemplateList(engine, table.TplCategory, dbKind) {
		s, err := e.RenderTemplate(tpl, rctx)
		if err != nil {
			return nil, err
		}
		out[tpl] = s
	}
	return out, nil
}
