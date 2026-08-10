//go:build ignore

package render

// substr 对应 Java String.substring；end 为 -1 时表示到串尾。
func substr(s string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if start > len(s) {
		return ""
	}
	if end < 0 {
		return s[start:]
	}
	if end > len(s) {
		end = len(s)
	}
	if end < start {
		end = start
	}
	return s[start:end]
}

// isNumberJavaType types.ts.vm 数值类型分支。
func isNumberJavaType(javaType string) bool {
	switch javaType {
	case "Long", "Integer", "Double", "Float", "BigDecimal":
		return true
	default:
		return false
	}
}
