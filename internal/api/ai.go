package api

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

type aiColumnCommentsReq struct {
	TableName    string                  `json:"tableName"`
	TableComment string                  `json:"tableComment"`
	Mode         string                  `json:"mode"`
	TargetLang   string                  `json:"targetLang"`
	Columns      []ai.ColumnCommentInput `json:"columns"`
}

func (s *Server) aiStatus(c *gin.Context) {
	ctx := c.Request.Context()
	if s.ai == nil {
		OK(c, ai.Status{Enabled: false, Ready: false, Impl: ai.ImplNative, Implementations: ai.ListImplOptions(""), Protocols: ai.ListProtocolOptions()})
		return
	}
	st, err := s.ai.Status(ctx)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, st)
}

func (s *Server) aiColumnComments(c *gin.Context) {
	if s.ai == nil || !s.ai.Enabled() {
		Fail(c, "AI 未启用，请在 config.yaml 设置 ai.enabled=true")
		return
	}
	var req aiColumnCommentsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	mode := ai.ColumnCommentMode(req.Mode)
	if mode == "" {
		mode = ai.ColumnCommentModeComment
	}
	items, resolved, err := s.ai.GenerateColumnComments(
		c.Request.Context(),
		ai.ResolveContext{TaskRole: model.AIModelRoleFast},
		req.TableName,
		req.TableComment,
		mode,
		req.TargetLang,
		req.Columns,
	)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	out := gin.H{"items": items, "impl": s.ai.Impl()}
	if resolved != nil {
		out["modelId"] = resolved.Model.ModelID
		out["modelName"] = resolved.Model.Name
		out["protocol"] = resolved.Protocol
		out["selection"] = resolved.Selection
	}
	OK(c, out)
}

type aiBatchChatReq struct {
	TableIDs []jsonInt64          `json:"tableIds"`
	Messages []ai.BatchChatMessage `json:"messages"`
}

func (s *Server) aiBatchChat(c *gin.Context) {
	if s.ai == nil || !s.ai.Enabled() {
		Fail(c, "AI 未启用，请在 config.yaml 设置 ai.enabled=true")
		return
	}
	var req aiBatchChatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	if len(req.TableIDs) == 0 {
		Fail(c, "请先勾选要修改的表")
		return
	}
	if len(req.Messages) == 0 {
		Fail(c, "请输入修改说明")
		return
	}
	ids := make([]int64, len(req.TableIDs))
	for i, id := range req.TableIDs {
		ids[i] = int64(id)
	}
	result, err := s.gen.BatchAIChat(c.Request.Context(), s.ai, ids, req.Messages)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, result)
}

func (s *Server) aiListModels(c *gin.Context) {
	list, err := s.aiModel.List(c.Request.Context())
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKRows(c, enrichAIModels(list))
}

func (s *Server) aiGetModel(c *gin.Context) {
	id, err := ParseInt64Param(c.Param("id"))
	if err != nil {
		Fail(c, "无效的模型 ID")
		return
	}
	m, err := s.aiModel.Get(c.Request.Context(), id)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	if m == nil {
		Fail(c, "模型不存在")
		return
	}
	OK(c, enrichAIModel(*m))
}

func (s *Server) aiAddModel(c *gin.Context) {
	var req aiModelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	m := req.toModel()
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.ModelID) == "" {
		Fail(c, "名称与 modelId 不能为空")
		return
	}
	if strings.TrimSpace(m.Protocol) == "" {
		m.Protocol = model.AIProtocolOpenAI
	}
	if err := s.aiModel.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) aiEditModel(c *gin.Context) {
	var req aiModelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	m := req.toModel()
	if m.ID <= 0 {
		Fail(c, "无效的模型 ID")
		return
	}
	if err := s.aiModel.Update(c.Request.Context(), &m); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) aiRemoveModel(c *gin.Context) {
	parts := strings.Split(c.Param("ids"), ",")
	ids, err := ParseInt64Slice(parts)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.aiModel.Delete(c.Request.Context(), ids); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) aiGetPreference(c *gin.Context) {
	p, err := s.aiModel.GetPreference(c.Request.Context())
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, enrichAIPreference(*p))
}

type aiPreferenceReq struct {
	SelectionMode string     `json:"selectionMode"`
	FixedModelID  *jsonInt64 `json:"fixedModelId"`
}

type aiModelReq struct {
	ID        jsonInt64 `json:"id"`
	Name      string    `json:"name"`
	ModelID   string    `json:"modelId"`
	Protocol  string    `json:"protocol"`
	BaseURL   string    `json:"baseUrl"`
	APIKey    string    `json:"apiKey"`
	Role      string    `json:"role"`
	Enabled   bool      `json:"enabled"`
	IsDefault bool      `json:"isDefault"`
	SortOrder int       `json:"sortOrder"`
	Remark    string    `json:"remark"`
}

func (r aiModelReq) toModel() model.AIModel {
	return model.AIModel{
		ID:        int64(r.ID),
		Name:      r.Name,
		ModelID:   r.ModelID,
		Protocol:  r.Protocol,
		BaseURL:   r.BaseURL,
		APIKey:    r.APIKey,
		Role:      r.Role,
		Enabled:   r.Enabled,
		IsDefault: r.IsDefault,
		SortOrder: r.SortOrder,
		Remark:    r.Remark,
	}
}

func (s *Server) aiSavePreference(c *gin.Context) {
	var req aiPreferenceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	mode := strings.TrimSpace(req.SelectionMode)
	if mode == "" {
		mode = model.AISelectionAuto
	}
	pref := &model.AIPreference{SelectionMode: mode}
	if req.FixedModelID != nil {
		v := int64(*req.FixedModelID)
		pref.FixedModelID = &v
	}
	if err := s.aiModel.SavePreference(c.Request.Context(), pref); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) aiTestModel(c *gin.Context) {
	var req aiModelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	m := req.toModel()
	if strings.TrimSpace(m.ModelID) == "" {
		Fail(c, "modelId 不能为空")
		return
	}
	if strings.TrimSpace(m.Protocol) == "" {
		m.Protocol = model.AIProtocolOpenAI
	}
	if m.ID > 0 && strings.TrimSpace(m.APIKey) == "" {
		existing, err := s.aiModel.Get(c.Request.Context(), m.ID)
		if err != nil {
			Fail(c, err.Error())
			return
		}
		if existing != nil {
			m.APIKey = existing.APIKey
			if strings.TrimSpace(m.BaseURL) == "" {
				m.BaseURL = existing.BaseURL
			}
			if strings.TrimSpace(m.Protocol) == "" {
				m.Protocol = existing.Protocol
			}
		}
	}
	if s.ai == nil {
		Fail(c, "AI 服务未初始化")
		return
	}
	if err := s.ai.TestModel(c.Request.Context(), m); err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, gin.H{"ok": true, "modelId": m.ModelID})
}

func enrichAIModel(m model.AIModel) gin.H {
	return gin.H{
		"id": strconv.FormatInt(m.ID, 10),
		"name": m.Name, "modelId": m.ModelID, "protocol": m.Protocol,
		"baseUrl": m.BaseURL, "apiKey": m.APIKey,
		"role": m.Role, "enabled": m.Enabled, "isDefault": m.IsDefault,
		"sortOrder": m.SortOrder, "remark": m.Remark,
	}
}

func enrichAIModels(list []model.AIModel) []gin.H {
	out := make([]gin.H, len(list))
	for i, m := range list {
		out[i] = enrichAIModel(m)
	}
	return out
}

func enrichAIPreference(p model.AIPreference) gin.H {
	out := gin.H{"selectionMode": p.SelectionMode}
	if p.FixedModelID != nil {
		out["fixedModelId"] = strconv.FormatInt(*p.FixedModelID, 10)
	}
	return out
}
