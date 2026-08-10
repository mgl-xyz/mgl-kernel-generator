package ai

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	templateChunkSoftLimit = 3500
	templateSingleMaxChars = 4500
)

// TemplateChunk 分步转换的一段源码。
type TemplateChunk struct {
	Index  int    `json:"index"`
	Title  string `json:"title"`
	Source string `json:"source"`
}

// PlanTemplateImport 将大段源码拆成多步；较短时建议单次转换。
func PlanTemplateImport(source, partKey string) ([]TemplateChunk, string) {
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, "single"
	}
	if len(source) <= templateSingleMaxChars {
		return []TemplateChunk{{Index: 0, Title: "全文", Source: source}}, "single"
	}
	chunks := splitSourceByKind(source, partKey)
	if len(chunks) <= 1 {
		chunks = splitByLineBudget(source, templateChunkSoftLimit)
	}
	if len(chunks) <= 1 {
		return []TemplateChunk{{Index: 0, Title: "全文", Source: source}}, "single"
	}
	return chunks, "staged"
}

func splitSourceByKind(source, partKey string) []TemplateChunk {
	lower := strings.ToLower(partKey)
	switch {
	case strings.Contains(lower, "vue") || strings.Contains(source, "<template"):
		return splitVueSource(source)
	case strings.Contains(source, "<?xml") || strings.Contains(source, "<mapper"):
		return splitXmlLike(source)
	default:
		return splitJavaLike(source)
	}
}

func splitJavaLike(source string) []TemplateChunk {
	lines := strings.Split(source, "\n")
	methodRe := regexp.MustCompile(`^\s+(public|protected|private|@)`)
	var starts []int
	for i, line := range lines {
		if i == 0 {
			continue
		}
		if methodRe.MatchString(line) {
			starts = append(starts, i)
		}
	}
	if len(starts) == 0 {
		return nil
	}
	var chunks []TemplateChunk
	idx := 0
	if starts[0] > 0 {
		head := strings.Join(lines[:starts[0]], "\n")
		if strings.TrimSpace(head) != "" {
			chunks = append(chunks, TemplateChunk{Index: idx, Title: "包声明与类头", Source: head})
			idx++
		}
	}
	for i, start := range starts {
		end := len(lines)
		if i+1 < len(starts) {
			end = starts[i+1]
		}
		seg := strings.Join(lines[start:end], "\n")
		title := inferJavaChunkTitle(lines[start])
		chunks = append(chunks, TemplateChunk{Index: idx, Title: title, Source: seg})
		idx++
	}
	return mergeSmallChunks(chunks, templateChunkSoftLimit)
}

func inferJavaChunkTitle(line string) string {
	l := strings.ToLower(strings.TrimSpace(line))
	switch {
	case strings.Contains(l, "@getmapping") && strings.Contains(l, "list"):
		return "列表接口"
	case strings.Contains(l, "@postmapping") && strings.Contains(l, "export"):
		return "导出接口"
	case strings.Contains(l, "@getmapping"):
		return "查询接口"
	case strings.Contains(l, "@postmapping"):
		return "新增/提交"
	case strings.Contains(l, "@putmapping"):
		return "修改接口"
	case strings.Contains(l, "@deletemapping"):
		return "删除接口"
	case strings.HasPrefix(l, "private ") && strings.Contains(l, " "):
		return "字段/成员"
	default:
		return "方法片段"
	}
}

func splitVueSource(source string) []TemplateChunk {
	tagRe := regexp.MustCompile(`(?m)^<(template|script|style)(\s|>)`)
	matches := tagRe.FindAllStringIndex(source, -1)
	if len(matches) < 2 {
		return splitByLineBudget(source, templateChunkSoftLimit)
	}
	var chunks []TemplateChunk
	idx := 0
	for i, m := range matches {
		start := m[0]
		end := len(source)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		seg := strings.TrimSpace(source[start:end])
		if seg == "" {
			continue
		}
		title := "Vue 片段"
		if strings.HasPrefix(seg, "<template") {
			title = "Vue template"
			if len(seg) > templateChunkSoftLimit {
				sub := splitByLineBudget(seg, templateChunkSoftLimit)
				for _, s := range sub {
					chunks = append(chunks, TemplateChunk{Index: idx, Title: s.Title, Source: s.Source})
					idx++
				}
				continue
			}
		} else if strings.HasPrefix(seg, "<script") {
			title = "Vue script"
		} else if strings.HasPrefix(seg, "<style") {
			title = "Vue style"
		}
		chunks = append(chunks, TemplateChunk{Index: idx, Title: title, Source: seg})
		idx++
	}
	return mergeSmallChunks(chunks, templateChunkSoftLimit)
}

func splitXmlLike(source string) []TemplateChunk {
	parts := strings.Split(source, "</select>")
	if len(parts) > 3 {
		var chunks []TemplateChunk
		for i, p := range parts {
			seg := p
			if i < len(parts)-1 {
				seg += "</select>"
			}
			if strings.TrimSpace(seg) == "" {
				continue
			}
			chunks = append(chunks, TemplateChunk{
				Index:  i,
				Title:  fmt.Sprintf("Mapper 片段 %d", i+1),
				Source: seg,
			})
		}
		return mergeSmallChunks(chunks, templateChunkSoftLimit)
	}
	return splitByLineBudget(source, templateChunkSoftLimit)
}

func splitByLineBudget(source string, maxChars int) []TemplateChunk {
	lines := strings.Split(source, "\n")
	var chunks []TemplateChunk
	var buf []string
	size := 0
	idx := 0
	for _, line := range lines {
		add := len(line) + 1
		if size+add > maxChars && len(buf) > 0 {
			chunks = append(chunks, TemplateChunk{
				Index:  idx,
				Title:  fmt.Sprintf("片段 %d", idx+1),
				Source: strings.Join(buf, "\n"),
			})
			idx++
			buf = nil
			size = 0
		}
		buf = append(buf, line)
		size += add
	}
	if len(buf) > 0 {
		chunks = append(chunks, TemplateChunk{
			Index:  idx,
			Title:  fmt.Sprintf("片段 %d", idx+1),
			Source: strings.Join(buf, "\n"),
		})
	}
	return chunks
}

func mergeSmallChunks(chunks []TemplateChunk, maxChars int) []TemplateChunk {
	if len(chunks) <= 1 {
		return chunks
	}
	var out []TemplateChunk
	var merged TemplateChunk
	for _, c := range chunks {
		if merged.Source == "" {
			merged = c
			continue
		}
		if len(merged.Source)+len(c.Source)+1 <= maxChars {
			merged.Source += "\n" + c.Source
			merged.Title += " + " + c.Title
			continue
		}
		out = append(out, merged)
		merged = c
	}
	if merged.Source != "" {
		out = append(out, merged)
	}
	for i := range out {
		out[i].Index = i
	}
	return out
}
