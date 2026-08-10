//go:build ignore

package render

import (
	"fmt"
	"sync"

	"github.com/viant/velty"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
)

type veltyPlan struct {
	render func(vars map[string]any) (string, error)
}

// VeltyRenderer 使用 github.com/viant/velty 渲染 .vm 模板。
type VeltyRenderer struct {
	cache sync.Map
}

func NewVeltyRenderer() (*VeltyRenderer, error) {
	return &VeltyRenderer{}, nil
}

func (v *VeltyRenderer) Render(src string, ctx *gen.RenderContext) (string, error) {
	src = preprocessVMTemplate(src)
	vars := buildVeltyVars(ctx)
	if c, ok := v.cache.Load(src); ok {
		return c.(*veltyPlan).render(vars)
	}
	p := velty.New()
	if err := p.RegisterFunction("substr", substr); err != nil {
		return "", fmt.Errorf("velty register substr: %w", err)
	}
	if err := p.RegisterFunction("isNumberJavaType", isNumberJavaType); err != nil {
		return "", fmt.Errorf("velty register isNumberJavaType: %w", err)
	}
	for name, sample := range veltySampleVars() {
		if err := p.DefineVariable(name, sample); err != nil {
			return "", fmt.Errorf("velty define %s: %w", name, err)
		}
	}
	exec, newState, err := p.Compile([]byte(src))
	if err != nil {
		return "", fmt.Errorf("velty compile: %w", err)
	}
	plan := &veltyPlan{
		render: func(vars map[string]any) (string, error) {
			state := newState()
			for k, val := range vars {
				if err := state.SetValue(k, val); err != nil {
					return "", fmt.Errorf("velty set %s: %w", k, err)
				}
			}
			if err := exec.Exec(state); err != nil {
				return "", fmt.Errorf("velty exec: %w", err)
			}
			return state.Buffer.String(), nil
		},
	}
	v.cache.Store(src, plan)
	return plan.render(vars)
}
