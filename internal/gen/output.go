package gen

import (
	"path/filepath"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// IsFrontendTemplate 前端产物：vue / ts。
func IsFrontendTemplate(template string) bool {
	return strings.Contains(template, "/vue/") || strings.Contains(template, "/ts/")
}

// IsBackendTemplate 后端产物：java / xml / sql。
func IsBackendTemplate(template string) bool {
	return !IsFrontendTemplate(template)
}

// RelativeOutputPath 生成相对路径（写入磁盘 / zip 内后端与 SQL）。
func RelativeOutputPath(template string, table *model.GenTable) string {
	return OutputFileName(template, table)
}

// ZipOutputFileName zip 内路径：前端产物置于 vue/ 下（vue/api、vue/views）。
func ZipOutputFileName(template string, table *model.GenTable) string {
	name := OutputFileName(template, table)
	if IsFrontendTemplate(template) {
		return "vue/" + name
	}
	return name
}

// AbsoluteOutputPath 将相对路径拼到根目录。
func AbsoluteOutputPath(root, template string, table *model.GenTable) string {
	root = strings.TrimSpace(root)
	if root == "" {
		return ""
	}
	return filepath.Join(root, filepath.FromSlash(RelativeOutputPath(template, table)))
}
