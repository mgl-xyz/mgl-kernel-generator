package ai

import (
	"context"
	"fmt"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

// Task 面向业务的高层任务（自动补注释、代码审查等），与底层框架无关。
type Task struct {
	Name   string
	Prompt string
	Vars   map[string]string
}

// TaskRunner 业务任务执行器；可组合 Chat / Agent。
type TaskRunner interface {
	Run(ctx context.Context, task Task) (string, error)
}

// CommentEnrichTask 为生成代码补 Javadoc/KDoc 的示例任务变量键。
const (
	VarSourceCode   = "sourceCode"
	VarClassName    = "className"
	VarPackageName  = "packageName"
	VarTableComment = "tableComment"
)

// NewCommentEnrichRunner 单轮 Chat 补注释（不依赖 Agent）。
func NewCommentEnrichRunner(s *Service) TaskRunner {
	return &commentEnrichRunner{svc: s}
}

type commentEnrichRunner struct {
	svc *Service
}

func (r *commentEnrichRunner) Run(ctx context.Context, task Task) (string, error) {
	system := `你是 Java/Kotlin 文档助手。只添加或完善 Javadoc/KDoc，不修改任何可执行代码与签名。`
	if task.Prompt != "" {
		system = task.Prompt
	}
	user := task.Vars[VarSourceCode]
	if user == "" {
		return "", fmt.Errorf("ai: %s is required", VarSourceCode)
	}
	if pkg := task.Vars[VarPackageName]; pkg != "" {
		user = "package " + pkg + "\n\n" + user
	}
	if cls := task.Vars[VarClassName]; cls != "" {
		user = "类名: " + cls + "\n\n" + user
	}
	if cmt := task.Vars[VarTableComment]; cmt != "" {
		user = "业务说明: " + cmt + "\n\n" + user
	}
	resp, err := r.svc.Chat(ctx, ResolveContext{TaskRole: model.AIModelRoleReasoning}, ChatRequest{
		Messages: []Message{
			{Role: RoleSystem, Content: system},
			{Role: RoleUser, Content: user},
		},
	})
	if err != nil {
		return "", err
	}
	return resp.Message.Content, nil
}
