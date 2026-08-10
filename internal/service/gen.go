package service

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/metadata"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
	"github.com/mgl-ee/mgl-kernel-generator/internal/render"
	"github.com/mgl-ee/mgl-kernel-generator/internal/store"
)

type GenService struct {
	Store  *store.Store
	Render *render.Engine
}

func NewGenService(st *store.Store) (*GenService, error) {
	eng, err := render.NewEngine()
	if err != nil {
		return nil, err
	}
	return &GenService{Store: st, Render: eng}, nil
}

func (s *GenService) ListGenTables(ctx context.Context, q store.GenTableQuery, pageNo, pageSize int) ([]model.GenTable, int64, error) {
	return s.Store.ListGenTables(ctx, q, pageNo, pageSize)
}

func (s *GenService) GetGenTable(ctx context.Context, id int64) (*model.GenTable, []model.GenTable, error) {
	table, err := s.Store.GetGenTableByID(ctx, id)
	if err != nil || table == nil {
		return nil, nil, err
	}
	all, err := s.Store.ListGenTableAll(ctx)
	return table, all, err
}

func (s *GenService) ListDbTables(ctx context.Context, dataName, tableName, tableComment string, pageNo, pageSize int) ([]model.GenTable, int64, error) {
	reader, err := s.openReader(ctx, dataName)
	if err != nil {
		return nil, 0, err
	}
	defer reader.Close()

	imported, err := s.Store.ListImportedTableNames(ctx, dataName)
	if err != nil {
		return nil, 0, err
	}
	importedSet := map[string]struct{}{}
	for _, n := range imported {
		importedSet[strings.ToLower(n)] = struct{}{}
	}

	tables, err := reader.ListTables(ctx)
	if err != nil {
		return nil, 0, err
	}
	var filtered []model.GenTable
	for _, t := range tables {
		if _, ok := importedSet[strings.ToLower(t.Name)]; ok {
			continue
		}
		if tableName != "" && !strings.Contains(strings.ToLower(t.Name), strings.ToLower(tableName)) {
			continue
		}
		if tableComment != "" && !strings.Contains(strings.ToLower(t.Comment), strings.ToLower(tableComment)) {
			continue
		}
		filtered = append(filtered, model.GenTable{
			TableName:    t.Name,
			TableComment: t.Comment,
			CreateTime:   t.CreateTime,
			UpdateTime:   t.UpdateTime,
		})
	}
	total := int64(len(filtered))
	start := (pageNo - 1) * pageSize
	if start < 0 {
		start = 0
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	end := start + pageSize
	if start > len(filtered) {
		return nil, total, nil
	}
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], total, nil
}

func (s *GenService) ImportTables(ctx context.Context, dataName string, tableNames []string) error {
	reader, err := s.openReader(ctx, dataName)
	if err != nil {
		return err
	}
	defer reader.Close()

	nameSet := map[string]struct{}{}
	for _, n := range tableNames {
		nameSet[n] = struct{}{}
	}
	all, err := reader.ListTables(ctx)
	if err != nil {
		return err
	}
	for _, tm := range all {
		if _, ok := nameSet[tm.Name]; !ok {
			continue
		}
		defaultSetID, _ := s.Store.GetDefaultTemplateSetID(ctx)
		full, err := reader.LoadTable(ctx, tm.Name)
		if err != nil || full == nil {
			return fmt.Errorf("加载表 %s 失败: %w", tm.Name, err)
		}
		t := model.GenTable{
			DataName:       dataName,
			TableName:      full.Name,
			TableComment:   full.Comment,
			TplCategory:    model.TplCRUD,
			TemplateEngine: gen.TemplateEngineGo,
			TemplateSetID:  defaultSetID,
			GenType:        "0",
			GenPath:        "/",
			Options:        "{}",
		}
		gen.InitTable(&t)
		if err := s.Store.InsertGenTable(ctx, &t); err != nil {
			return err
		}
		cols := metadata.ToGenColumns(full, t.TableID)
		tableCopy := t
		for i := range cols {
			gen.InitColumnField(&cols[i], &tableCopy)
		}
		if err := s.Store.InsertGenColumns(ctx, cols); err != nil {
			return err
		}
	}
	return nil
}

func (s *GenService) UpdateGenTable(ctx context.Context, t *model.GenTable) error {
	if t.TplCategory == model.TplTree {
		if err := validateTreeOptions(t); err != nil {
			return err
		}
	}
	t.FunctionName = gen.NormalizeColumnComment(t.FunctionName)
	gen.NormalizeColumnComments(t.Columns)
	return s.Store.UpdateGenTable(ctx, t)
}

func (s *GenService) DeleteGenTables(ctx context.Context, ids []int64) error {
	if err := ValidateTableIDs(ids); err != nil {
		return err
	}
	return s.Store.DeleteGenTables(ctx, ids)
}

func (s *GenService) BatchPatchCommon(ctx context.Context, patch store.BatchCommonPatch, ids []int64) error {
	if err := ValidateTableIDs(ids); err != nil {
		return err
	}
	return s.Store.BatchPatchCommon(ctx, ids, patch)
}

func (s *GenService) SynchDb(ctx context.Context, tableID int64) error {
	table, err := s.Store.GetGenTableByID(ctx, tableID)
	if err != nil || table == nil {
		return fmt.Errorf("表不存在")
	}
	reader, err := s.openReader(ctx, table.DataName)
	if err != nil {
		return err
	}
	defer reader.Close()
	meta, err := reader.LoadTable(ctx, table.TableName)
	if err != nil || meta == nil {
		return fmt.Errorf("数据库中找不到表 %s", table.TableName)
	}
	cols := metadata.ToGenColumns(meta, tableID)
	for i := range cols {
		gen.InitColumnField(&cols[i], table)
	}
	return s.Store.ReplaceColumns(ctx, tableID, cols)
}

func (s *GenService) PreviewCode(ctx context.Context, tableID int64) (map[string]string, error) {
	table, dbKind, err := s.loadTableForGenerate(ctx, tableID)
	if err != nil {
		return nil, err
	}
	files, err := s.Render.RenderAll(table, dbKind, gen.ExportOptions{}, s.templateReader(ctx, table.TemplateSetID))
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(files))
	for tpl, content := range files {
		out[gen.ZipOutputFileName(tpl, table)] = content
	}
	return out, nil
}

func ValidateTableIDs(ids []int64) error {
	if len(ids) == 0 {
		return fmt.Errorf("请选择要操作的表")
	}
	return nil
}

func (s *GenService) DownloadCode(ctx context.Context, tableIDs []int64, policy gen.FileConflictPolicy, exportOpts gen.ExportOptions) ([]byte, error) {
	if err := ValidateTableIDs(tableIDs); err != nil {
		return nil, err
	}
	if err := validateExportOptions(exportOpts); err != nil {
		return nil, err
	}
	merged := make(map[string][]byte)
	for _, id := range tableIDs {
		table, dbKind, err := s.loadTableForGenerate(ctx, id)
		if err != nil {
			return nil, err
		}
		files, err := s.Render.RenderAll(table, dbKind, exportOpts, s.templateReader(ctx, table.TemplateSetID))
		if err != nil {
			return nil, err
		}
		for tpl, content := range files {
			name := gen.ZipOutputFileName(tpl, table)
			gen.ZipMergePolicy(policy, merged, name, []byte(content))
		}
	}
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	for name, content := range merged {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(content); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *GenService) GenerateToPath(ctx context.Context, tableID int64) error {
	table, dbKind, err := s.loadTableForGenerate(ctx, tableID)
	if err != nil {
		return err
	}
	files, err := s.Render.RenderAll(table, dbKind, gen.ExportOptions{}, s.templateReader(ctx, table.TemplateSetID))
	if err != nil {
		return err
	}
	for tpl, content := range files {
		if gen.SkipWriteToDisk(tpl) {
			continue
		}
		path := gen.GenPath(table, tpl)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// WriteCodeToDirs 将代码写入指定后端/前端根目录（至少填一项）。
func (s *GenService) WriteCodeToDirs(ctx context.Context, tableIDs []int64, backendRoot, frontendRoot string, policy gen.FileConflictPolicy, exportOpts gen.ExportOptions) (gen.WriteStats, error) {
	var stats gen.WriteStats
	if err := ValidateTableIDs(tableIDs); err != nil {
		return stats, err
	}
	if err := validateExportOptions(exportOpts); err != nil {
		return stats, err
	}
	backendRoot = strings.TrimSpace(backendRoot)
	frontendRoot = strings.TrimSpace(frontendRoot)
	if backendRoot == "" && frontendRoot == "" {
		return stats, fmt.Errorf("请填写后端或前端目标目录")
	}
	for _, id := range tableIDs {
		table, dbKind, err := s.loadTableForGenerate(ctx, id)
		if err != nil {
			return stats, err
		}
		files, err := s.Render.RenderAll(table, dbKind, exportOpts, s.templateReader(ctx, table.TemplateSetID))
		if err != nil {
			return stats, err
		}
		for tpl, content := range files {
			var abs string
			switch {
			case gen.IsFrontendTemplate(tpl):
				abs = gen.AbsoluteOutputPath(frontendRoot, tpl, table)
			case gen.IsBackendTemplate(tpl):
				abs = gen.AbsoluteOutputPath(backendRoot, tpl, table)
			default:
				continue
			}
			if abs == "" {
				continue
			}
			outcome, err := gen.WriteFileWithPolicy(abs, []byte(content), policy)
			if err != nil {
				return stats, err
			}
			stats.Add(outcome)
		}
	}
	if stats.Written == 0 {
		return stats, fmt.Errorf("未写入任何文件，请检查目录、冲突策略与所选表")
	}
	return stats, nil
}

func (s *GenService) loadTableForGenerate(ctx context.Context, tableID int64) (*model.GenTable, string, error) {
	table, err := s.Store.GetGenTableByID(ctx, tableID)
	if err != nil || table == nil {
		return nil, "", fmt.Errorf("表 %d 不存在", tableID)
	}
	gen.NormalizeColumnComments(table.Columns)
	for i := range table.Columns {
		gen.InitColumnField(&table.Columns[i], table)
	}
	table.MenuIDs = gen.NewMenuIDs(6)
	gen.SetPkColumn(table)
	dbKind := "mysql"
	if ds, _ := s.Store.GetDataSourceByName(ctx, table.DataName); ds != nil {
		switch ds.DbType {
		case model.DbPostgreSQL:
			dbKind = "postgres"
		case model.DbOracle:
			dbKind = "oracle"
		case model.DbSQLServer:
			dbKind = "sqlserver"
		}
	}
	return table, dbKind, nil
}

func (s *GenService) templateReader(ctx context.Context, setID int64) render.ContentReader {
	if setID == 0 || setID == model.BuiltinTemplateSetID {
		return nil
	}
	overrides, err := s.Store.MapTemplateContentsBySet(ctx, setID)
	if err != nil || len(overrides) == 0 {
		return nil
	}
	return render.MergeContentReader(overrides, render.EmbeddedContentReader)
}

func validateExportOptions(opts gen.ExportOptions) error {
	if len(opts.Parts) == 0 {
		return nil
	}
	templates := gen.ResolveTemplates(gen.TemplateEngineGo, model.TplCRUD, "mysql", opts)
	if len(templates) == 0 {
		return fmt.Errorf("请至少选择一项导出内容")
	}
	return nil
}

func (s *GenService) DefaultSQLDBKind(ctx context.Context, tableID int64) (string, error) {
	table, dbKind, err := s.loadTableForGenerate(ctx, tableID)
	if err != nil {
		return "", err
	}
	_ = table
	return gen.NormalizeSQLDBKind(dbKind), nil
}

func (s *GenService) openReader(ctx context.Context, dataName string) (metadata.Reader, error) {
	_ = ctx
	if dataName == "" || dataName == "default" {
		return nil, fmt.Errorf("请先在 SQLite 中配置名为 %q 的数据源", dataName)
	}
	ds, err := s.Store.GetDataSourceByName(context.Background(), dataName)
	if err != nil {
		return nil, err
	}
	if ds == nil {
		return nil, fmt.Errorf("数据源 %q 未配置，请在 Web 管理端添加数据源", dataName)
	}
	if !ds.Enabled {
		return nil, fmt.Errorf("数据源 %q 已禁用", dataName)
	}
	return metadata.Open(ds)
}

func validateTreeOptions(t *model.GenTable) error {
	t.MergeParamsToOptions()
	o := model.ParseOptions(t.Options)
	if o.TreeCode == "" {
		return fmt.Errorf("树编码字段不能为空")
	}
	if o.TreeParentCode == "" {
		return fmt.Errorf("树父编码字段不能为空")
	}
	if o.TreeName == "" {
		return fmt.Errorf("树名称字段不能为空")
	}
	return nil
}

type DataSourceService struct{ Store *store.Store }

func NewDataSourceService(st *store.Store) *DataSourceService { return &DataSourceService{Store: st} }

func (s *DataSourceService) List(ctx context.Context, q store.DataSourceQuery, pageNo, pageSize int) ([]model.DataSourceConfig, int64, error) {
	return s.Store.ListDataSources(ctx, q, pageNo, pageSize)
}

func (s *DataSourceService) Get(ctx context.Context, id int64) (*model.DataSourceConfig, error) {
	return s.Store.GetDataSourceByID(ctx, id)
}

func (s *DataSourceService) Create(ctx context.Context, d *model.DataSourceConfig) error {
	if d.Name == "" {
		return fmt.Errorf("数据源名称不能为空")
	}
	return s.Store.InsertDataSource(ctx, d)
}

func (s *DataSourceService) Update(ctx context.Context, d *model.DataSourceConfig) error {
	return s.Store.UpdateDataSource(ctx, d)
}

func (s *DataSourceService) Delete(ctx context.Context, ids []int64) error {
	return s.Store.DeleteDataSources(ctx, ids)
}

func (s *DataSourceService) TestConnection(d *model.DataSourceConfig) error {
	return metadata.TestConnection(d)
}

func (s *DataSourceService) DataNames(ctx context.Context) ([]string, error) {
	return s.Store.ListDataSourceNames(ctx)
}
