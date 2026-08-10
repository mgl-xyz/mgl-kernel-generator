package api

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
	"github.com/mgl-ee/mgl-kernel-generator/internal/store"
)

func (s *Server) templateParts(c *gin.Context) {
	OKRows(c, gen.ExportPartsMeta())
}

func (s *Server) templateSetList(c *gin.Context) {
	pageNo, pageSize := ParsePage(c)
	list, total, err := s.tpl.ListSets(c.Request.Context(), store.TemplateSetQuery{Name: c.Query("name")}, pageNo, pageSize)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKPage(c, enrichTemplateSets(list), total, pageNo, pageSize)
}

func (s *Server) templateSetOptions(c *gin.Context) {
	list, err := s.tpl.ListEnabledSets(c.Request.Context())
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKRows(c, enrichTemplateSets(list))
}

func (s *Server) templateSetGet(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("id"))
	set, err := s.tpl.GetSet(c.Request.Context(), id)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	if set == nil {
		Fail(c, "模板套件不存在")
		return
	}
	OK(c, enrichTemplateSet(*set))
}

type templateSetCreateReq struct {
	model.TemplateSet
	CloneFromBuiltin bool `json:"cloneFromBuiltin"`
}

func (s *Server) templateSetAdd(c *gin.Context) {
	var req templateSetCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.tpl.CreateSet(c.Request.Context(), &req.TemplateSet, req.CloneFromBuiltin); err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, enrichTemplateSet(req.TemplateSet))
}

func (s *Server) templateSetEdit(c *gin.Context) {
	var set model.TemplateSet
	if err := c.ShouldBindJSON(&set); err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.tpl.UpdateSet(c.Request.Context(), &set); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) templateSetRemove(c *gin.Context) {
	ids, err := ParseInt64Slice(strings.Split(c.Param("id"), ","))
	if err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.tpl.DeleteSets(c.Request.Context(), ids); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) templateSetDefault(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("id"))
	if err := s.tpl.SetDefault(c.Request.Context(), id); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) templateSetCloneBuiltin(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("id"))
	if err := s.tpl.CloneFromBuiltin(c.Request.Context(), id); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) templateFileList(c *gin.Context) {
	setID, _ := ParseInt64Param(c.Param("id"))
	list, err := s.tpl.ListFiles(c.Request.Context(), setID)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKRows(c, enrichTemplateFiles(list))
}

func (s *Server) templateFileGet(c *gin.Context) {
	setID, _ := ParseInt64Param(c.Param("id"))
	fileID, _ := ParseInt64Param(c.Query("fileId"))
	filePath := c.Query("filePath")
	f, err := s.tpl.GetFileContent(c.Request.Context(), setID, fileID, filePath)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, enrichTemplateFile(*f))
}

func (s *Server) templateFileSave(c *gin.Context) {
	var f model.TemplateFile
	if err := c.ShouldBindJSON(&f); err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.tpl.SaveFile(c.Request.Context(), &f); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) templateFileRemove(c *gin.Context) {
	ids, err := ParseInt64Slice(strings.Split(c.Param("ids"), ","))
	if err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.tpl.DeleteFiles(c.Request.Context(), ids); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) templateAiImport(c *gin.Context) {
	if s.ai == nil || !s.ai.Enabled() {
		Fail(c, "AI 未启用，请在 config.yaml 设置 ai.enabled=true")
		return
	}
	var in ai.TemplateImportInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, err.Error())
		return
	}
	result, resolved, err := s.ai.ImportTemplate(c.Request.Context(), ai.ResolveContext{TaskRole: model.AIModelRoleGeneral}, in)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	out := gin.H{
		"partKey":     result.PartKey,
		"filePath":    result.FilePath,
		"tplCategory": result.TplCategory,
		"sqlDbKind":   result.SQLDBKind,
		"content":     result.Content,
		"explanation": result.Explanation,
	}
	if resolved != nil {
		out["modelId"] = resolved.Model.ModelID
		out["modelName"] = resolved.Model.Name
	}
	OK(c, out)
}

func (s *Server) templateAiImportPlan(c *gin.Context) {
	if s.ai == nil || !s.ai.Enabled() {
		Fail(c, "AI 未启用，请在 config.yaml 设置 ai.enabled=true")
		return
	}
	var in ai.TemplateImportPlanInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, err.Error())
		return
	}
	plan, err := s.ai.PlanTemplateImportAI(c.Request.Context(), in)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, plan)
}

func (s *Server) templateAiImportStep(c *gin.Context) {
	if s.ai == nil || !s.ai.Enabled() {
		Fail(c, "AI 未启用，请在 config.yaml 设置 ai.enabled=true")
		return
	}
	var in ai.TemplateImportStepInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, err.Error())
		return
	}
	result, resolved, err := s.ai.ImportTemplateStep(c.Request.Context(), ai.ResolveContext{TaskRole: model.AIModelRoleGeneral}, in)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	out := gin.H{
		"partKey":            result.PartKey,
		"filePath":           result.FilePath,
		"fragment":           result.Fragment,
		"accumulatedContent": result.AccumulatedContent,
		"explanation":        result.Explanation,
		"chunkIndex":         result.ChunkIndex,
		"totalChunks":        result.TotalChunks,
		"done":               result.Done,
	}
	if resolved != nil {
		out["modelId"] = resolved.Model.ModelID
		out["modelName"] = resolved.Model.Name
	}
	OK(c, out)
}

func enrichTemplateSet(set model.TemplateSet) gin.H {
	return gin.H{
		"id":          strconv.FormatInt(set.ID, 10),
		"code":        set.Code,
		"name":        set.Name,
		"description": set.Description,
		"isBuiltin":   set.IsBuiltin,
		"isDefault":   set.IsDefault,
		"enabled":     set.Enabled,
		"sortOrder":   set.SortOrder,
		"fileCount":   set.FileCount,
		"createTime":  set.CreateTime,
		"updateTime":  set.UpdateTime,
	}
}

func enrichTemplateSets(list []model.TemplateSet) []gin.H {
	out := make([]gin.H, len(list))
	for i, set := range list {
		out[i] = enrichTemplateSet(set)
	}
	return out
}

func enrichTemplateFile(f model.TemplateFile) gin.H {
	return gin.H{
		"id":          strconv.FormatInt(f.ID, 10),
		"setId":       strconv.FormatInt(f.SetID, 10),
		"partKey":     f.PartKey,
		"filePath":    f.FilePath,
		"tplCategory": f.TplCategory,
		"sqlDbKind":   f.SQLDBKind,
		"content":     f.Content,
		"createTime":  f.CreateTime,
		"updateTime":  f.UpdateTime,
	}
}

func enrichTemplateFiles(list []model.TemplateFile) []gin.H {
	out := make([]gin.H, len(list))
	for i, f := range list {
		out[i] = enrichTemplateFile(f)
	}
	return out
}
