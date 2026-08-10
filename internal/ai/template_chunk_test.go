package ai

import (
	"strings"
	"testing"
)

func TestPlanTemplateImport_singleSmall(t *testing.T) {
	src := "public class Foo {}"
	chunks, mode := PlanTemplateImport(src, "domain")
	if mode != "single" || len(chunks) != 1 {
		t.Fatalf("want single 1 chunk, got mode=%s len=%d", mode, len(chunks))
	}
}

func TestPlanTemplateImport_stagedJava(t *testing.T) {
	var b strings.Builder
	b.WriteString("package pub.mgl.demo;\n\npublic class UserController {\n")
	for i := 0; i < 120; i++ {
		b.WriteString("    @GetMapping(\"/list\")\n    public void list" + itoa(i) + "() { /* comment */ }\n\n")
	}
	b.WriteString("}\n")
	src := b.String()
	if len(src) < templateSingleMaxChars {
		t.Fatalf("test source too short: %d", len(src))
	}
	chunks, mode := PlanTemplateImport(src, "controller")
	if mode != "staged" {
		t.Fatalf("want staged, got %s (len=%d chunks=%d)", mode, len(src), len(chunks))
	}
	if len(chunks) < 2 {
		t.Fatalf("want multiple chunks, got %d", len(chunks))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for n > 0 {
		d = append(d, byte('0'+n%10))
		n /= 10
	}
	for i, j := 0, len(d)-1; i < j; i, j = i+1, j-1 {
		d[i], d[j] = d[j], d[i]
	}
	return string(d)
}

func TestMergeTemplateFragments(t *testing.T) {
	got := mergeTemplateFragments("line1", "line2")
	if got != "line1\nline2" {
		t.Fatalf("merge: %q", got)
	}
}
