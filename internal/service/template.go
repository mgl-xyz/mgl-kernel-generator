package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
	"github.com/mgl-ee/mgl-kernel-generator/internal/render"
	"github.com/mgl-ee/mgl-kernel-generator/internal/store"
)

type TemplateService struct {
	Store *store.Store
}

func NewTemplateService(st *store.Store) *TemplateService {
	return &TemplateService{Store: st}
}

func (s *TemplateService) ListSets(ctx context.Context, q store.TemplateSetQuery, pageNo, pageSize int) ([]model.TemplateSet, int64, error) {
	return s.Store.ListTemplateSets(ctx, q, pageNo, pageSize)
}

func (s *TemplateService) ListEnabledSets(ctx context.Context) ([]model.TemplateSet, error) {
	return s.Store.ListEnabledTemplateSets(ctx)
}

func (s *TemplateService) GetSet(ctx context.Context, id int64) (*model.TemplateSet, error) {
	return s.Store.GetTemplateSetByID(ctx, id)
}

func (s *TemplateService) CreateSet(ctx context.Context, set *model.TemplateSet, cloneFromBuiltin bool) error {
	set.Code = strings.TrimSpace(set.Code)
	set.Name = strings.TrimSpace(set.Name)
	if set.Code == "" || set.Name == "" {
		return fmt.Errorf("编码与名称不能为空")
	}
	if set.Code == model.BuiltinTemplateSetCode {
		return fmt.Errorf("编码 builtin 为系统保留")
	}
	existing, err := s.Store.GetTemplateSetByCode(ctx, set.Code)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("编码 %s 已存在", set.Code)
	}
	set.IsBuiltin = false
	if err := s.Store.InsertTemplateSet(ctx, set); err != nil {
		return err
	}
	if cloneFromBuiltin {
		return s.CloneFromBuiltin(ctx, set.ID)
	}
	return nil
}

func (s *TemplateService) UpdateSet(ctx context.Context, set *model.TemplateSet) error {
	if set.ID == model.BuiltinTemplateSetID {
		return fmt.Errorf("内置模板套件不可编辑")
	}
	existing, err := s.Store.GetTemplateSetByID(ctx, set.ID)
	if err != nil || existing == nil {
		return fmt.Errorf("模板套件不存在")
	}
	if existing.IsBuiltin {
		return fmt.Errorf("内置模板套件不可编辑")
	}
	set.Code = strings.TrimSpace(set.Code)
	set.Name = strings.TrimSpace(set.Name)
	if set.Code == "" || set.Name == "" {
		return fmt.Errorf("编码与名称不能为空")
	}
	byCode, err := s.Store.GetTemplateSetByCode(ctx, set.Code)
	if err != nil {
		return err
	}
	if byCode != nil && byCode.ID != set.ID {
		return fmt.Errorf("编码 %s 已存在", set.Code)
	}
	return s.Store.UpdateTemplateSet(ctx, set)
}

func (s *TemplateService) DeleteSets(ctx context.Context, ids []int64) error {
	return s.Store.DeleteTemplateSets(ctx, ids)
}

func (s *TemplateService) SetDefault(ctx context.Context, id int64) error {
	set, err := s.Store.GetTemplateSetByID(ctx, id)
	if err != nil || set == nil {
		return fmt.Errorf("模板套件不存在")
	}
	if !set.Enabled {
		return fmt.Errorf("请先启用该模板套件")
	}
	return s.Store.SetDefaultTemplateSet(ctx, id)
}

func (s *TemplateService) ListFiles(ctx context.Context, setID int64) ([]model.TemplateFile, error) {
	set, err := s.Store.GetTemplateSetByID(ctx, setID)
	if err != nil || set == nil {
		return nil, fmt.Errorf("模板套件不存在")
	}
	if set.IsBuiltin || setID == model.BuiltinTemplateSetID {
		return s.listBuiltinFiles()
	}
	return s.Store.ListTemplateFiles(ctx, setID)
}

func (s *TemplateService) listBuiltinFiles() ([]model.TemplateFile, error) {
	paths, err := render.ListGoTemplates()
	if err != nil {
		return nil, err
	}
	out := make([]model.TemplateFile, 0, len(paths))
	for _, p := range paths {
		partKey, tplCategory, sqlDBKind := store.InferTemplateFileMeta(p)
		out = append(out, model.TemplateFile{
			SetID:       model.BuiltinTemplateSetID,
			PartKey:     partKey,
			FilePath:    p,
			TplCategory: tplCategory,
			SQLDBKind:   sqlDBKind,
		})
	}
	return out, nil
}

func (s *TemplateService) GetFileContent(ctx context.Context, setID int64, fileID int64, filePath string) (*model.TemplateFile, error) {
	set, err := s.Store.GetTemplateSetByID(ctx, setID)
	if err != nil || set == nil {
		return nil, fmt.Errorf("模板套件不存在")
	}
	if set.IsBuiltin || setID == model.BuiltinTemplateSetID {
		path := strings.TrimSpace(filePath)
		if path == "" && fileID > 0 {
			return nil, fmt.Errorf("内置套件请传 filePath")
		}
		content, err := render.ReadEmbeddedTemplate(path)
		if err != nil {
			return nil, err
		}
		partKey, tplCategory, sqlDBKind := store.InferTemplateFileMeta(path)
		return &model.TemplateFile{
			SetID:       model.BuiltinTemplateSetID,
			PartKey:     partKey,
			FilePath:    path,
			TplCategory: tplCategory,
			SQLDBKind:   sqlDBKind,
			Content:     content,
		}, nil
	}
	if fileID > 0 {
		f, err := s.Store.GetTemplateFileByID(ctx, fileID)
		if err != nil || f == nil {
			return nil, fmt.Errorf("模板文件不存在")
		}
		return f, nil
	}
	path := strings.TrimSpace(filePath)
	if path == "" {
		return nil, fmt.Errorf("请指定 fileId 或 filePath")
	}
	f, err := s.Store.GetTemplateFileByPath(ctx, setID, path)
	if err != nil || f == nil {
		return nil, fmt.Errorf("模板文件不存在")
	}
	return f, nil
}

func (s *TemplateService) SaveFile(ctx context.Context, f *model.TemplateFile) error {
	set, err := s.Store.GetTemplateSetByID(ctx, f.SetID)
	if err != nil || set == nil {
		return fmt.Errorf("模板套件不存在")
	}
	if set.IsBuiltin || f.SetID == model.BuiltinTemplateSetID {
		return fmt.Errorf("内置模板套件不可修改，请新建自定义套件")
	}
	f.FilePath = strings.TrimSpace(f.FilePath)
	if f.FilePath == "" {
		return fmt.Errorf("filePath 不能为空")
	}
	if f.PartKey == "" {
		f.PartKey, f.TplCategory, f.SQLDBKind = store.InferTemplateFileMeta(f.FilePath)
	}
	return s.Store.UpsertTemplateFile(ctx, f)
}

func (s *TemplateService) DeleteFiles(ctx context.Context, ids []int64) error {
	return s.Store.DeleteTemplateFiles(ctx, ids)
}

func (s *TemplateService) CloneFromBuiltin(ctx context.Context, setID int64) error {
	set, err := s.Store.GetTemplateSetByID(ctx, setID)
	if err != nil || set == nil {
		return fmt.Errorf("模板套件不存在")
	}
	if set.IsBuiltin {
		return fmt.Errorf("内置套件无需克隆")
	}
	if err := s.Store.DeleteTemplateFilesBySet(ctx, setID); err != nil {
		return err
	}
	paths, err := render.ListGoTemplates()
	if err != nil {
		return err
	}
	for _, path := range paths {
		content, err := render.ReadEmbeddedTemplate(path)
		if err != nil {
			return err
		}
		partKey, tplCategory, sqlDBKind := store.InferTemplateFileMeta(path)
		if err := s.Store.UpsertTemplateFile(ctx, &model.TemplateFile{
			SetID:       setID,
			PartKey:     partKey,
			FilePath:    path,
			TplCategory: tplCategory,
			SQLDBKind:   sqlDBKind,
			Content:     content,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *TemplateService) TemplateReader(ctx context.Context, setID int64) (render.ContentReader, error) {
	if setID == 0 || setID == model.BuiltinTemplateSetID {
		return nil, nil
	}
	overrides, err := s.Store.MapTemplateContentsBySet(ctx, setID)
	if err != nil {
		return nil, err
	}
	if len(overrides) == 0 {
		return nil, nil
	}
	return render.MergeContentReader(overrides, render.EmbeddedContentReader), nil
}

func (s *TemplateService) DefaultPartPath(partKey string, tplCategory string, sqlDBKind string) string {
	switch partKey {
	case gen.ExportPartDomain:
		return "go/java/domain.java.tmpl"
	case gen.ExportPartVo:
		return "go/java/vo.java.tmpl"
	case gen.ExportPartBo:
		return "go/java/bo.java.tmpl"
	case gen.ExportPartMapper:
		return "go/java/mapper.java.tmpl"
	case gen.ExportPartService:
		return "go/java/service.java.tmpl"
	case gen.ExportPartServiceImpl:
		return "go/java/serviceImpl.java.tmpl"
	case gen.ExportPartController:
		return "go/java/controller.java.tmpl"
	case gen.ExportPartMapperXml:
		return "go/xml/mapper.xml.tmpl"
	case gen.ExportPartAPI:
		return "go/ts/api.ts.tmpl"
	case gen.ExportPartTypes:
		return "go/ts/types.ts.tmpl"
	case gen.ExportPartVue:
		if tplCategory == model.TplTree {
			return "go/vue/index-tree.vue.tmpl"
		}
		return "go/vue/index.vue.tmpl"
	case gen.ExportPartSQL:
		return gen.SqlTemplateForDB(sqlDBKind)
	default:
		return ""
	}
}
