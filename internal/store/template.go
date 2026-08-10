package store

import (
	"context"
	"database/sql"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

type TemplateSetQuery struct {
	Name string
}

func (s *Store) ListTemplateSets(ctx context.Context, q TemplateSetQuery, pageNo, pageSize int) ([]model.TemplateSet, int64, error) {
	where := "1=1"
	args := []any{}
	if q.Name != "" {
		where += " AND (name LIKE ? OR code LIKE ?)"
		args = append(args, like(q.Name), like(q.Name))
	}
	var total int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM t_template_set WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if pageNo <= 0 {
		pageNo = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize
	argsPage := append(append([]any{}, args...), pageSize, offset)
	rows, err := s.db.QueryContext(ctx, `SELECT s.id, s.code, s.name, s.description, s.is_builtin, s.is_default, s.enabled, s.sort_order, s.create_time, s.update_time,
		(SELECT COUNT(*) FROM t_template_file f WHERE f.set_id = s.id) AS file_count
		FROM t_template_set s WHERE `+where+` ORDER BY s.sort_order ASC, s.id ASC LIMIT ? OFFSET ?`, argsPage...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var list []model.TemplateSet
	for rows.Next() {
		item, err := scanTemplateSet(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, item)
	}
	return list, total, rows.Err()
}

func (s *Store) ListEnabledTemplateSets(ctx context.Context) ([]model.TemplateSet, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT s.id, s.code, s.name, s.description, s.is_builtin, s.is_default, s.enabled, s.sort_order, s.create_time, s.update_time,
		(SELECT COUNT(*) FROM t_template_file f WHERE f.set_id = s.id) AS file_count
		FROM t_template_set s WHERE s.enabled = 1 ORDER BY s.sort_order ASC, s.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.TemplateSet
	for rows.Next() {
		item, err := scanTemplateSet(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *Store) GetTemplateSetByID(ctx context.Context, id int64) (*model.TemplateSet, error) {
	row := s.db.QueryRowContext(ctx, `SELECT s.id, s.code, s.name, s.description, s.is_builtin, s.is_default, s.enabled, s.sort_order, s.create_time, s.update_time,
		(SELECT COUNT(*) FROM t_template_file f WHERE f.set_id = s.id) AS file_count
		FROM t_template_set s WHERE s.id = ?`, id)
	item, err := scanTemplateSet(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *Store) GetTemplateSetByCode(ctx context.Context, code string) (*model.TemplateSet, error) {
	row := s.db.QueryRowContext(ctx, `SELECT s.id, s.code, s.name, s.description, s.is_builtin, s.is_default, s.enabled, s.sort_order, s.create_time, s.update_time,
		(SELECT COUNT(*) FROM t_template_file f WHERE f.set_id = s.id) AS file_count
		FROM t_template_set s WHERE s.code = ?`, code)
	item, err := scanTemplateSet(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *Store) InsertTemplateSet(ctx context.Context, set *model.TemplateSet) error {
	id, err := s.NextID(ctx)
	if err != nil {
		return err
	}
	set.ID = id
	now := nowISO()
	_, err = s.db.ExecContext(ctx, `INSERT INTO t_template_set (id, code, name, description, is_builtin, is_default, enabled, sort_order, create_time, update_time)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		set.ID, set.Code, set.Name, set.Description, boolInt(set.IsBuiltin), boolInt(set.IsDefault), boolInt(set.Enabled), set.SortOrder, now, now)
	return err
}

func (s *Store) UpdateTemplateSet(ctx context.Context, set *model.TemplateSet) error {
	now := nowISO()
	_, err := s.db.ExecContext(ctx, `UPDATE t_template_set SET code=?, name=?, description=?, enabled=?, sort_order=?, update_time=? WHERE id=? AND is_builtin = 0`,
		set.Code, set.Name, set.Description, boolInt(set.Enabled), set.SortOrder, now, set.ID)
	return err
}

func (s *Store) SetDefaultTemplateSet(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE t_template_set SET is_default = 0`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE t_template_set SET is_default = 1, update_time = ? WHERE id = ?`, nowISO(), id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteTemplateSets(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		if id == model.BuiltinTemplateSetID {
			continue
		}
		set, err := s.GetTemplateSetByID(ctx, id)
		if err != nil {
			return err
		}
		if set != nil && set.IsBuiltin {
			continue
		}
		if _, err := s.db.ExecContext(ctx, `DELETE FROM t_template_set WHERE id = ? AND is_builtin = 0`, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListTemplateFiles(ctx context.Context, setID int64) ([]model.TemplateFile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, set_id, part_key, file_path, tpl_category, sql_db_kind, create_time, update_time
		FROM t_template_file WHERE set_id = ? ORDER BY file_path`, setID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.TemplateFile
	for rows.Next() {
		f, err := scanTemplateFileMeta(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	return list, rows.Err()
}

func (s *Store) GetTemplateFileByID(ctx context.Context, id int64) (*model.TemplateFile, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, set_id, part_key, file_path, tpl_category, sql_db_kind, content, create_time, update_time
		FROM t_template_file WHERE id = ?`, id)
	f, err := scanTemplateFile(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) GetTemplateFileByPath(ctx context.Context, setID int64, filePath string) (*model.TemplateFile, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, set_id, part_key, file_path, tpl_category, sql_db_kind, content, create_time, update_time
		FROM t_template_file WHERE set_id = ? AND file_path = ?`, setID, filePath)
	f, err := scanTemplateFile(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) MapTemplateContentsBySet(ctx context.Context, setID int64) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT file_path, content FROM t_template_file WHERE set_id = ?`, setID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var path, content string
		if err := rows.Scan(&path, &content); err != nil {
			return nil, err
		}
		out[path] = content
	}
	return out, rows.Err()
}

func (s *Store) UpsertTemplateFile(ctx context.Context, f *model.TemplateFile) error {
	existing, err := s.GetTemplateFileByPath(ctx, f.SetID, f.FilePath)
	if err != nil {
		return err
	}
	now := nowISO()
	if existing != nil {
		f.ID = existing.ID
		_, err = s.db.ExecContext(ctx, `UPDATE t_template_file SET part_key=?, tpl_category=?, sql_db_kind=?, content=?, update_time=? WHERE id=?`,
			f.PartKey, f.TplCategory, f.SQLDBKind, f.Content, now, f.ID)
		return err
	}
	id, err := s.NextID(ctx)
	if err != nil {
		return err
	}
	f.ID = id
	_, err = s.db.ExecContext(ctx, `INSERT INTO t_template_file (id, set_id, part_key, file_path, tpl_category, sql_db_kind, content, create_time, update_time)
		VALUES (?,?,?,?,?,?,?,?,?)`,
		f.ID, f.SetID, f.PartKey, f.FilePath, f.TplCategory, f.SQLDBKind, f.Content, now, now)
	return err
}

func (s *Store) DeleteTemplateFiles(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM t_template_file WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DeleteTemplateFilesBySet(ctx context.Context, setID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM t_template_file WHERE set_id = ?`, setID)
	return err
}

func InferTemplateFileMeta(filePath string) (partKey, tplCategory, sqlDBKind string) {
	partKey = gen.TemplatePartKey(filePath)
	tplCategory = model.TemplateTplCategoryAll
	sqlDBKind = ""
	if strings.Contains(filePath, "index-tree.vue") {
		tplCategory = model.TemplateTplCategoryTree
	} else if strings.Contains(filePath, "index.vue") {
		tplCategory = model.TemplateTplCategoryCRUD
	}
	switch {
	case strings.Contains(filePath, "/oracle/"):
		sqlDBKind = "oracle"
	case strings.Contains(filePath, "/postgres/"):
		sqlDBKind = "postgres"
	case strings.Contains(filePath, "/sqlserver/"):
		sqlDBKind = "sqlserver"
	case strings.Contains(filePath, "/sql/") && strings.HasSuffix(filePath, "sql.tmpl"):
		sqlDBKind = "mysql"
	}
	return partKey, tplCategory, sqlDBKind
}

func scanTemplateSet(row rowScanner) (model.TemplateSet, error) {
	var set model.TemplateSet
	var desc string
	var builtin, def, enabled int
	var ct, ut sql.NullString
	var fileCount int
	err := row.Scan(&set.ID, &set.Code, &set.Name, &desc, &builtin, &def, &enabled, &set.SortOrder, &ct, &ut, &fileCount)
	if err != nil {
		return set, err
	}
	set.Description = desc
	set.IsBuiltin = builtin == 1
	set.IsDefault = def == 1
	set.Enabled = enabled == 1
	set.FileCount = fileCount
	set.CreateTime = parseTime(ct)
	set.UpdateTime = parseTime(ut)
	return set, nil
}

func scanTemplateFileMeta(row rowScanner) (model.TemplateFile, error) {
	var f model.TemplateFile
	var ct, ut sql.NullString
	err := row.Scan(&f.ID, &f.SetID, &f.PartKey, &f.FilePath, &f.TplCategory, &f.SQLDBKind, &ct, &ut)
	f.CreateTime = parseTime(ct)
	f.UpdateTime = parseTime(ut)
	return f, err
}

func scanTemplateFile(row rowScanner) (model.TemplateFile, error) {
	var f model.TemplateFile
	var ct, ut sql.NullString
	err := row.Scan(&f.ID, &f.SetID, &f.PartKey, &f.FilePath, &f.TplCategory, &f.SQLDBKind, &f.Content, &ct, &ut)
	f.CreateTime = parseTime(ct)
	f.UpdateTime = parseTime(ut)
	return f, err
}

func (s *Store) GetDefaultTemplateSetID(ctx context.Context) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM t_template_set WHERE is_default = 1 ORDER BY id LIMIT 1`).Scan(&id)
	if err == sql.ErrNoRows {
		return model.BuiltinTemplateSetID, nil
	}
	if err != nil {
		return model.BuiltinTemplateSetID, err
	}
	return id, nil
}

func (s *Store) seedBuiltinTemplateSet() error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM t_template_set WHERE code = ?`, model.BuiltinTemplateSetCode).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	now := nowISO()
	_, err := s.db.Exec(`INSERT INTO t_template_set (id, code, name, description, is_builtin, is_default, enabled, sort_order, create_time, update_time)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		model.BuiltinTemplateSetID, model.BuiltinTemplateSetCode, "内置默认模板", "随程序发布的 Go text/template 模板包", 1, 1, 1, 0, now, now)
	return err
}
