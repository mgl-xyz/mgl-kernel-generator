package gen

import "github.com/mgl-ee/mgl-kernel-generator/internal/id"

// NewMenuIDs 生成菜单 SQL 用的 6 个雪花 ID。
func NewMenuIDs(n int) []int64 {
	out := make([]int64, n)
	for i := 0; i < n; i++ {
		out[i] = id.Next()
	}
	return out
}
