package gen

const (
	TemplateEngineVM = "vm"
	TemplateEngineGo = "go"
)

// NormalizeTemplateEngine 固定 go：内核 .vm 已转为 text/template，生成物与 Velocity 一致。
func NormalizeTemplateEngine(engine string) string {
	_ = engine
	return TemplateEngineGo
}

// TemplateEngineLabel 供界面展示。
func TemplateEngineLabel(engine string) string {
	_ = engine
	return "Go text/template"
}
