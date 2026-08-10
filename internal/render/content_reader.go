package render

import (
	"fmt"
	"io/fs"
)

// ContentReader 按模板相对路径（如 go/java/domain.java.tmpl）读取内容。
type ContentReader func(templatePath string) ([]byte, error)

// EmbeddedContentReader 读取内嵌默认模板。
func EmbeddedContentReader(templatePath string) ([]byte, error) {
	return fs.ReadFile(templateFS, "templates/"+templatePath)
}

// ReadEmbeddedTemplate 读取内嵌模板文本。
func ReadEmbeddedTemplate(templatePath string) (string, error) {
	data, err := EmbeddedContentReader(templatePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// MergeContentReader 优先 overrides，缺失时回退 fallback。
func MergeContentReader(overrides map[string]string, fallback ContentReader) ContentReader {
	if fallback == nil {
		fallback = EmbeddedContentReader
	}
	return func(templatePath string) ([]byte, error) {
		if overrides != nil {
			if content, ok := overrides[templatePath]; ok && content != "" {
				return []byte(content), nil
			}
		}
		return fallback(templatePath)
	}
}

// MapContentReader 从 map 读取，无 fallback。
func MapContentReader(overrides map[string]string) ContentReader {
	return func(templatePath string) ([]byte, error) {
		content, ok := overrides[templatePath]
		if !ok {
			return nil, fmt.Errorf("template not found: %s", templatePath)
		}
		return []byte(content), nil
	}
}
