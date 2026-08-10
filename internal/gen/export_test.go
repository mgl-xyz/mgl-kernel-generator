package gen

import (
	"testing"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

func TestResolveTemplatesAllParts(t *testing.T) {
	got := ResolveTemplates(TemplateEngineGo, model.TplCRUD, "mysql", ExportOptions{})
	if len(got) != 12 {
		t.Fatalf("all parts: got %d templates, want 12", len(got))
	}
}

func TestResolveTemplatesSelectedParts(t *testing.T) {
	opts := ExportOptions{Parts: []string{ExportPartController, ExportPartSQL}, SQLDBs: []string{"mysql", "oracle"}}
	got := ResolveTemplates(TemplateEngineGo, model.TplCRUD, "postgres", opts)
	if len(got) != 3 {
		t.Fatalf("selected parts: got %v", got)
	}
	if TemplatePartKey(got[0]) != ExportPartController {
		t.Fatalf("first = %s", got[0])
	}
}

func TestSqlOutputSuffix(t *testing.T) {
	if sqlOutputSuffix("go/sql/sql.tmpl") != "" {
		t.Fatal("mysql suffix")
	}
	if sqlOutputSuffix("go/sql/oracle/sql.tmpl") != ".oracle" {
		t.Fatal("oracle suffix")
	}
}
