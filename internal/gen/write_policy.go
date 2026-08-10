package gen

import (
	"os"
	"path/filepath"
	"strings"
)

// FileConflictPolicy 目标路径已存在时的处理方式。
type FileConflictPolicy string

const (
	ConflictOverwrite FileConflictPolicy = "overwrite" // 覆盖
	ConflictIgnore    FileConflictPolicy = "ignore"    // 忽略：跳过已存在
	ConflictKeep      FileConflictPolicy = "keep"      // 保留：不覆盖已有文件
)

// WriteOutcome 单次写入结果。
type WriteOutcome int

const (
	WriteOutcomeWritten WriteOutcome = iota
	WriteOutcomeSkipped
)

// ParseConflictPolicy 解析策略，非法或空为 overwrite。
func ParseConflictPolicy(s string) FileConflictPolicy {
	switch FileConflictPolicy(strings.ToLower(strings.TrimSpace(s))) {
	case ConflictIgnore, ConflictKeep, ConflictOverwrite:
		return FileConflictPolicy(strings.ToLower(strings.TrimSpace(s)))
	default:
		return ConflictOverwrite
	}
}

// WriteFileWithPolicy 按策略写入文件。
func WriteFileWithPolicy(path string, data []byte, policy FileConflictPolicy) (WriteOutcome, error) {
	policy = ParseConflictPolicy(string(policy))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return WriteOutcomeSkipped, err
	}
	_, err := os.Stat(path)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return WriteOutcomeSkipped, err
	}
	switch policy {
	case ConflictIgnore, ConflictKeep:
		if exists {
			return WriteOutcomeSkipped, nil
		}
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return WriteOutcomeSkipped, err
	}
	return WriteOutcomeWritten, nil
}

// WriteStats 批量写入统计。
type WriteStats struct {
	Written int `json:"written"`
	Skipped int `json:"skipped"`
}

func (s *WriteStats) Add(outcome WriteOutcome) {
	switch outcome {
	case WriteOutcomeWritten:
		s.Written++
	case WriteOutcomeSkipped:
		s.Skipped++
	}
}

// ZipMergePolicy 多表 zip 内同路径：overwrite 后者覆盖；ignore/keep 保留先出现的。
func ZipMergePolicy(policy FileConflictPolicy, files map[string][]byte, relPath string, content []byte) {
	policy = ParseConflictPolicy(string(policy))
	if _, exists := files[relPath]; exists {
		switch policy {
		case ConflictIgnore, ConflictKeep:
			return
		}
	}
	files[relPath] = content
}
