package gen

import (
	"testing"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

func TestZipOutputFileName(t *testing.T) {
	table := &model.GenTable{
		ClassName:    "User",
		ModuleName:   "system",
		BusinessName: "user",
		PackageName:  "pub.mgl.system",
	}

	cases := []struct {
		template, want string
	}{
		{"go/java/domain.java.tmpl", "main/java/pub/mgl/system/user/domain/User.java"},
		{"go/ts/api.ts.tmpl", "vue/api/system/user/index.ts"},
		{"go/ts/types.ts.tmpl", "vue/api/system/user/types.ts"},
		{"go/vue/index.vue.tmpl", "vue/views/system/user/index.vue"},
	}
	for _, c := range cases {
		got := ZipOutputFileName(c.template, table)
		if got != c.want {
			t.Errorf("ZipOutputFileName(%q) = %q, want %q", c.template, got, c.want)
		}
	}
}

func TestRelativeOutputPathFrontendNoVuePrefix(t *testing.T) {
	table := &model.GenTable{
		ClassName:    "User",
		ModuleName:   "system",
		BusinessName: "user",
		PackageName:  "pub.mgl.system",
	}
	got := RelativeOutputPath("go/ts/api.ts.tmpl", table)
	if got != "api/system/user/index.ts" {
		t.Fatalf("RelativeOutputPath = %q, want api/system/user/index.ts", got)
	}
}
