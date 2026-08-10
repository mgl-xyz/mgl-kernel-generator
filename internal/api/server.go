package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
	"github.com/mgl-ee/mgl-kernel-generator/internal/config"
	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
	"github.com/mgl-ee/mgl-kernel-generator/internal/service"
	"github.com/mgl-ee/mgl-kernel-generator/internal/store"
	"github.com/mgl-ee/mgl-kernel-generator/internal/webui"
)

type Server struct {
	cfg     *config.Config
	gen     *service.GenService
	ds      *service.DataSourceService
	ai      *ai.Service
	aiModel *service.AIModelService
	tpl     *service.TemplateService
}

func NewServer(cfg *config.Config, genSvc *service.GenService, dsSvc *service.DataSourceService, aiSvc *ai.Service, aiModelSvc *service.AIModelService, tplSvc *service.TemplateService) *Server {
	return &Server{cfg: cfg, gen: genSvc, ds: dsSvc, ai: aiSvc, aiModel: aiModelSvc, tpl: tplSvc}
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), s.cors(), s.optionalAPIKey())

	tool := r.Group("/tool/gen")
	{
		tool.GET("/list", s.genList)
		tool.GET("/db/list", s.dbList)
		tool.GET("/column/:tableId", s.columnList)
		tool.POST("/importTable", s.importTable)
		tool.PUT("", s.editSave)
		tool.PUT("/batchCommon", s.batchCommon)
		tool.DELETE("/:tableIds", s.remove)
		tool.GET("/preview/:tableId", s.preview)
		tool.GET("/download/:tableId", s.downloadOne)
		tool.GET("/genCode/:tableId", s.genCodePath)
		tool.GET("/synchDb/:tableId", s.synchDb)
		tool.GET("/batchGenCode", s.batchDownload)
		tool.POST("/generate", s.generateCode)
		tool.GET("/exportOptions", s.exportOptions)
		tool.GET("/getDataNames", s.getDataNames)
		tool.GET("/templateEngines", s.templateEngines)
		tool.GET("/templateSets/options", s.templateSetOptions)
		tpl := tool.Group("/templates")
		{
			tpl.GET("/parts", s.templateParts)
			tpl.GET("/sets/list", s.templateSetList)
			tpl.GET("/sets/:id", s.templateSetGet)
			tpl.POST("/sets", s.templateSetAdd)
			tpl.PUT("/sets", s.templateSetEdit)
			tpl.DELETE("/sets/:id", s.templateSetRemove)
			tpl.PUT("/sets/:id/default", s.templateSetDefault)
			tpl.POST("/sets/:id/cloneFromBuiltin", s.templateSetCloneBuiltin)
			tpl.GET("/sets/:id/files", s.templateFileList)
			tpl.GET("/sets/:id/file", s.templateFileGet)
			tpl.PUT("/files", s.templateFileSave)
			tpl.DELETE("/files/:ids", s.templateFileRemove)
			tpl.POST("/ai/import", s.templateAiImport)
			tpl.POST("/ai/import/plan", s.templateAiImportPlan)
			tpl.POST("/ai/import/step", s.templateAiImportStep)
		}
		tool.GET("/ai/status", s.aiStatus)
		tool.POST("/ai/columnComments", s.aiColumnComments)
		tool.POST("/ai/batchChat", s.aiBatchChat)
		tool.GET("/ai/models", s.aiListModels)
		tool.GET("/ai/models/:id", s.aiGetModel)
		tool.POST("/ai/models", s.aiAddModel)
		tool.PUT("/ai/models", s.aiEditModel)
		tool.DELETE("/ai/models/:ids", s.aiRemoveModel)
		tool.GET("/ai/preference", s.aiGetPreference)
		tool.PUT("/ai/preference", s.aiSavePreference)
		tool.POST("/ai/models/testConnection", s.aiTestModel)
		tool.GET("/:tableId", s.genInfo)
	}

	ds := r.Group("/generator/dataSourceConfigurations")
	{
		ds.GET("/list", s.dsList)
		ds.GET("/:id", s.dsGet)
		ds.POST("", s.dsAdd)
		ds.PUT("", s.dsEdit)
		ds.POST("/testConnection", s.dsTest)
		ds.DELETE("/:ids", s.dsRemove)
	}

	r.GET("/health", func(c *gin.Context) { OK(c, "ok") })
	webui.Mount(r)
	return r
}

func (s *Server) cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
		c.Header("Access-Control-Expose-Headers", "Content-Disposition")
		if c.Request.Method == http.MethodOptions {
			c.Status(http.StatusNoContent)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (s *Server) optionalAPIKey() gin.HandlerFunc {
	key := s.cfg.Server.APIKey
	return func(c *gin.Context) {
		if key != "" && c.GetHeader("X-API-Key") != key {
			Fail(c, "invalid api key")
			c.Abort()
			return
		}
		c.Next()
	}
}

func (s *Server) genList(c *gin.Context) {
	pageNo, pageSize := ParsePage(c)
	q := store.GenTableQuery{
		DataName:     c.Query("dataName"),
		TableName:    c.Query("tableName"),
		TableComment: c.Query("tableComment"),
	}
	list, total, err := s.gen.ListGenTables(c.Request.Context(), q, pageNo, pageSize)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKPage(c, enrichTables(list), total, pageNo, pageSize)
}

func (s *Server) dbList(c *gin.Context) {
	pageNo, pageSize := ParsePage(c)
	list, total, err := s.gen.ListDbTables(c.Request.Context(), c.Query("dataName"), c.Query("tableName"), c.Query("tableComment"), pageNo, pageSize)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKPage(c, enrichTables(list), total, pageNo, pageSize)
}

func (s *Server) columnList(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("tableId"))
	cols, err := s.gen.Store.ListColumnsByTableID(c.Request.Context(), id)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKPage(c, enrichColumns(cols), int64(len(cols)), 1, len(cols))
}

func (s *Server) genInfo(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("tableId"))
	info, all, err := s.gen.GetGenTable(c.Request.Context(), id)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	cols := info.Columns
	OK(c, gin.H{
		"info":   enrichTable(*info),
		"rows":   enrichColumns(cols),
		"tables": enrichTables(all),
	})
}

func (s *Server) importTable(c *gin.Context) {
	tables := c.Query("tables")
	dataName := c.Query("dataName")
	if tables == "" {
		Fail(c, "tables 不能为空")
		return
	}
	names := strings.Split(tables, ",")
	if err := s.gen.ImportTables(c.Request.Context(), dataName, names); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) editSave(c *gin.Context) {
	var t model.GenTable
	if err := c.ShouldBindJSON(&t); err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.gen.UpdateGenTable(c.Request.Context(), &t); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

type batchCommonReq struct {
	TableIDs       []jsonInt64 `json:"tableIds"`
	PackageName    string      `json:"packageName"`
	ModuleName     string      `json:"moduleName"`
	FunctionAuthor string      `json:"functionAuthor"`
	SyncParentMenu *bool       `json:"syncParentMenu"`
	ParentMenuID   *string     `json:"parentMenuId"`
}

type jsonInt64 int64

func (j *jsonInt64) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*j = jsonInt64(v)
	return nil
}

func (s *Server) batchCommon(c *gin.Context) {
	var req batchCommonReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	if len(req.TableIDs) == 0 {
		Fail(c, "请先勾选要批量修改的表")
		return
	}
	ids := make([]int64, len(req.TableIDs))
	for i, id := range req.TableIDs {
		ids[i] = int64(id)
	}
	sync := req.SyncParentMenu != nil && *req.SyncParentMenu
	if err := s.gen.BatchPatchCommon(c.Request.Context(), store.BatchCommonPatch{
		PackageName:    req.PackageName,
		ModuleName:     req.ModuleName,
		FunctionAuthor: req.FunctionAuthor,
		SyncParentMenu: sync,
		ParentMenuID:   req.ParentMenuID,
	}, ids); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) remove(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("tableIds"))
	if raw == "" {
		Fail(c, "请选择要删除的表")
		return
	}
	parts := strings.Split(raw, ",")
	ids, err := ParseInt64Slice(parts)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.gen.DeleteGenTables(c.Request.Context(), ids); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) preview(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("tableId"))
	m, err := s.gen.PreviewCode(c.Request.Context(), id)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, m)
}

func (s *Server) downloadOne(c *gin.Context) {
	id, err := ParseInt64Param(c.Param("tableId"))
	if err != nil || id <= 0 {
		Fail(c, "无效的表编号")
		return
	}
	data, err := s.gen.DownloadCode(c.Request.Context(), []int64{id}, gen.ConflictOverwrite, gen.ExportOptions{})
	if err != nil {
		Fail(c, err.Error())
		return
	}
	c.Header("Content-Disposition", `attachment; filename="mgl-kernel-generator.zip"`)
	c.Data(http.StatusOK, "application/octet-stream", data)
}

func (s *Server) batchDownload(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("tableIdStr"))
	if raw == "" {
		Fail(c, "请选择要生成的表")
		return
	}
	parts := strings.Split(raw, ",")
	ids, err := ParseInt64Slice(parts)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	data, err := s.gen.DownloadCode(c.Request.Context(), ids, gen.ConflictOverwrite, gen.ExportOptions{})
	if err != nil {
		Fail(c, err.Error())
		return
	}
	c.Header("Content-Disposition", `attachment; filename="mgl-kernel-generator.zip"`)
	c.Data(http.StatusOK, "application/octet-stream", data)
}

type generateCodeReq struct {
	TableIDs       []jsonInt64 `json:"tableIds"`
	Mode           string      `json:"mode"` // zip | path
	BackendPath    string      `json:"backendPath"`
	FrontendPath   string      `json:"frontendPath"`
	ConflictPolicy string      `json:"conflictPolicy"` // overwrite | ignore | keep
	ExportParts    []string    `json:"exportParts"`
	SQLDBs         []string    `json:"sqlDbs"`
}

func parseExportOptions(parts, sqlDBs []string) gen.ExportOptions {
	return gen.ExportOptions{
		Parts:  parts,
		SQLDBs: sqlDBs,
	}
}

func (s *Server) exportOptions(c *gin.Context) {
	tableID, err := ParseInt64Param(c.Query("tableId"))
	if err != nil || tableID <= 0 {
		Fail(c, "请指定 tableId")
		return
	}
	defaultSQL, err := s.gen.DefaultSQLDBKind(c.Request.Context(), tableID)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, gin.H{
		"parts":        gen.ExportPartsMeta(),
		"sqlDbTypes":   gen.SupportedSQLDBTypes(),
		"defaultSqlDb": defaultSQL,
		"defaultParts": gen.AllExportPartValues(),
	})
}

func (s *Server) generateCode(c *gin.Context) {
	var req generateCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, err.Error())
		return
	}
	if len(req.TableIDs) == 0 {
		Fail(c, "请选择要生成的表")
		return
	}
	ids := make([]int64, len(req.TableIDs))
	for i, id := range req.TableIDs {
		ids[i] = int64(id)
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "zip"
	}
	policy := gen.ParseConflictPolicy(req.ConflictPolicy)
	exportOpts := parseExportOptions(req.ExportParts, req.SQLDBs)
	switch mode {
	case "zip":
		data, err := s.gen.DownloadCode(c.Request.Context(), ids, policy, exportOpts)
		if err != nil {
			Fail(c, err.Error())
			return
		}
		c.Header("Content-Disposition", `attachment; filename="mgl-kernel-generator.zip"`)
		c.Data(http.StatusOK, "application/octet-stream", data)
	case "path":
		stats, err := s.gen.WriteCodeToDirs(c.Request.Context(), ids, req.BackendPath, req.FrontendPath, policy, exportOpts)
		if err != nil {
			Fail(c, err.Error())
			return
		}
		OK(c, gin.H{"written": stats.Written, "skipped": stats.Skipped})
	default:
		Fail(c, "mode 须为 zip 或 path")
	}
}

func (s *Server) genCodePath(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("tableId"))
	if err := s.gen.GenerateToPath(c.Request.Context(), id); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) synchDb(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("tableId"))
	if err := s.gen.SynchDb(c.Request.Context(), id); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) templateEngines(c *gin.Context) {
	OKRows(c, []gin.H{
		{"value": gen.TemplateEngineGo, "label": gen.TemplateEngineLabel(gen.TemplateEngineGo)},
	})
}

func (s *Server) getDataNames(c *gin.Context) {
	names, err := s.ds.DataNames(c.Request.Context())
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKRows(c, names)
}

func enrichTable(t model.GenTable) gin.H {
	return gin.H{
		"tableId": strconv.FormatInt(t.TableID, 10), "dataName": t.DataName, "tableName": t.TableName, "tableComment": t.TableComment,
		"subTableName": t.SubTableName, "subTableFkName": t.SubTableFkName, "className": t.ClassName,
		"tplCategory": t.TplCategory, "packageName": t.PackageName, "moduleName": t.ModuleName,
		"businessName": t.BusinessName, "functionName": t.FunctionName, "functionAuthor": t.FunctionAuthor,
		"genType": t.GenType, "templateEngine": gen.NormalizeTemplateEngine(t.TemplateEngine),
		"templateEngineLabel": gen.TemplateEngineLabel(t.TemplateEngine),
		"templateSetId": strconv.FormatInt(t.TemplateSetID, 10),
		"genPath": t.GenPath, "options": t.Options, "remark": t.Remark,
		"treeCode": t.TreeCode, "treeParentCode": t.TreeParentCode, "treeName": t.TreeName,
		"parentMenuId": t.ParentMenuID, "parentMenuName": t.ParentMenuName,
		"tree": t.IsTree(), "crud": t.IsCrud(), "columns": enrichColumns(t.Columns),
	}
}

func enrichTables(list []model.GenTable) []gin.H {
	out := make([]gin.H, len(list))
	for i, t := range list {
		out[i] = enrichTable(t)
	}
	return out
}

func enrichColumns(cols []model.GenTableColumn) []gin.H {
	out := make([]gin.H, len(cols))
	for i, c := range cols {
		out[i] = gin.H{
			"columnId": strconv.FormatInt(c.ColumnID, 10), "tableId": strconv.FormatInt(c.TableID, 10), "columnName": c.ColumnName, "columnComment": c.ColumnComment,
			"columnType": c.ColumnType, "javaType": c.JavaType, "javaField": c.JavaField,
			"isPk": c.IsPk, "isIncrement": c.IsIncrement, "isRequired": c.IsRequired,
			"isInsert": c.IsInsert, "isEdit": c.IsEdit, "isList": c.IsList, "isQuery": c.IsQuery,
			"queryType": c.QueryType, "htmlType": c.HTMLType, "dictType": c.DictType, "sort": c.Sort,
			"pk": c.Pk(), "increment": c.Increment(), "required": c.Required(), "insert": c.Insert(),
			"edit": c.Edit(), "list": c.List(), "query": c.Query(), "superColumn": c.IsSuperColumn(),
			"usableColumn": c.UsableColumn(), "capJavaField": c.CapJavaField(),
		}
	}
	return out
}

// --- datasource ---

func (s *Server) dsList(c *gin.Context) {
	pageNo, pageSize := ParsePage(c)
	list, total, err := s.ds.List(c.Request.Context(), store.DataSourceQuery{Name: c.Query("name")}, pageNo, pageSize)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OKPage(c, list, total, pageNo, pageSize)
}

func (s *Server) dsGet(c *gin.Context) {
	id, _ := ParseInt64Param(c.Param("id"))
	d, err := s.ds.Get(c.Request.Context(), id)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, d)
}

func (s *Server) dsAdd(c *gin.Context) {
	var d model.DataSourceConfig
	if err := c.ShouldBindJSON(&d); err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.ds.Create(c.Request.Context(), &d); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) dsEdit(c *gin.Context) {
	var d model.DataSourceConfig
	if err := c.ShouldBindJSON(&d); err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.ds.Update(c.Request.Context(), &d); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}

func (s *Server) dsTest(c *gin.Context) {
	var d model.DataSourceConfig
	if err := c.ShouldBindJSON(&d); err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.ds.TestConnection(&d); err != nil {
		Fail(c, err.Error())
		return
	}
	OK(c, true)
}

func (s *Server) dsRemove(c *gin.Context) {
	parts := strings.Split(c.Param("ids"), ",")
	ids, err := ParseInt64Slice(parts)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	if err := s.ds.Delete(c.Request.Context(), ids); err != nil {
		Fail(c, err.Error())
		return
	}
	OKMsg(c)
}
