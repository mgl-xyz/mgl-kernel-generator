package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/mgl-ee/mgl-kernel-generator/internal/gen"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

func (s *Store) ListGenTables(ctx context.Context, q GenTableQuery, pageNo, pageSize int) ([]model.GenTable, int64, error) {
	where := []string{"1=1"}
	args := []any{}
	if q.DataName != "" {
		where = append(where, "data_name = ?")
		args = append(args, q.DataName)
	}
	if q.TableName != "" {
		where = append(where, "lower(table_name) LIKE ?")
		args = append(args, like(strings.ToLower(q.TableName)))
	}
	if q.TableComment != "" {
		where = append(where, "lower(table_comment) LIKE ?")
		args = append(args, like(strings.ToLower(q.TableComment)))
	}
	wsql := strings.Join(where, " AND ")
	var total int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM t_gen_table WHERE "+wsql, args...).Scan(&total); err != nil {
		return nil, 0, fmtErr("count gen_table", err)
	}
	if pageNo <= 0 {
		pageNo = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize
	argsPage := append(append([]any{}, args...), pageSize, offset)
	rows, err := s.db.QueryContext(ctx, `SELECT table_id, data_name, table_name, table_comment, sub_table_name, sub_table_fk_name,
		class_name, tpl_category, package_name, module_name, business_name, function_name, function_author,
		gen_type, template_engine, template_set_id, gen_path, options, remark, create_time, update_time
		FROM t_gen_table WHERE `+wsql+` ORDER BY update_time DESC LIMIT ? OFFSET ?`, argsPage...)
	if err != nil {
		return nil, 0, fmtErr("list gen_table", err)
	}
	defer rows.Close()
	var list []model.GenTable
	for rows.Next() {
		t, err := scanGenTableRow(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, t)
	}
	return list, total, rows.Err()
}

type GenTableQuery struct {
	DataName     string
	TableName    string
	TableComment string
}

func (s *Store) GetGenTableByID(ctx context.Context, tableID int64) (*model.GenTable, error) {
	row := s.db.QueryRowContext(ctx, `SELECT table_id, data_name, table_name, table_comment, sub_table_name, sub_table_fk_name,
		class_name, tpl_category, package_name, module_name, business_name, function_name, function_author,
		gen_type, template_engine, template_set_id, gen_path, options, remark, create_time, update_time FROM t_gen_table WHERE table_id = ?`, tableID)
	t, err := scanGenTableRow(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmtErr("get gen_table", err)
	}
	cols, err := s.ListColumnsByTableID(ctx, tableID)
	if err != nil {
		return nil, err
	}
	t.Columns = cols
	t.ApplyOptionsFromJSON()
	return &t, nil
}

func (s *Store) ListGenTableAll(ctx context.Context) ([]model.GenTable, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT table_id, table_name, class_name FROM t_gen_table ORDER BY table_name`)
	if err != nil {
		return nil, fmtErr("list all gen_table", err)
	}
	defer rows.Close()
	var list []model.GenTable
	for rows.Next() {
		var t model.GenTable
		if err := rows.Scan(&t.TableID, &t.TableName, &t.ClassName); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (s *Store) ListImportedTableNames(ctx context.Context, dataName string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT table_name FROM t_gen_table WHERE data_name = ?`, dataName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		names = append(names, n)
	}
	return names, rows.Err()
}

func (s *Store) InsertGenTable(ctx context.Context, t *model.GenTable) error {
	id, err := s.NextID(ctx)
	if err != nil {
		return err
	}
	t.TableID = id
	now := nowISO()
	_, err = s.db.ExecContext(ctx, `INSERT INTO t_gen_table (
		table_id, data_name, table_name, table_comment, sub_table_name, sub_table_fk_name, class_name, tpl_category,
		package_name, module_name, business_name, function_name, function_author, gen_type, template_engine, template_set_id, gen_path, options, remark, create_time, update_time
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.TableID, t.DataName, t.TableName, t.TableComment, t.SubTableName, t.SubTableFkName, t.ClassName, t.TplCategory,
		t.PackageName, t.ModuleName, t.BusinessName, t.FunctionName, t.FunctionAuthor, t.GenType, gen.NormalizeTemplateEngine(t.TemplateEngine), normalizeTemplateSetID(t.TemplateSetID), t.GenPath, t.Options, t.Remark, now, now)
	return err
}

func (s *Store) InsertGenColumns(ctx context.Context, cols []model.GenTableColumn) error {
	for _, c := range cols {
		id, err := s.NextID(ctx)
		if err != nil {
			return err
		}
		now := nowISO()
		_, err = s.db.ExecContext(ctx, `INSERT INTO t_gen_table_column (
			column_id, table_id, column_name, column_comment, column_type, java_type, java_field,
			is_pk, is_increment, is_required, is_insert, is_edit, is_list, is_query, query_type, html_type, dict_type, sort, create_time, update_time
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			id, c.TableID, c.ColumnName, c.ColumnComment, c.ColumnType, c.JavaType, c.JavaField,
			c.IsPk, c.IsIncrement, c.IsRequired, c.IsInsert, c.IsEdit, c.IsList, c.IsQuery, c.QueryType, c.HTMLType, c.DictType, c.Sort, now, now)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) UpdateGenTable(ctx context.Context, t *model.GenTable) error {
	t.MergeParamsToOptions()
	now := nowISO()
	_, err := s.db.ExecContext(ctx, `UPDATE t_gen_table SET
		table_name=?, table_comment=?, sub_table_name=?, sub_table_fk_name=?, class_name=?, tpl_category=?, package_name=?, module_name=?,
		business_name=?, function_name=?, function_author=?, gen_type=?, template_engine=?, template_set_id=?, gen_path=?, options=?, remark=?, update_time=?
		WHERE table_id=?`,
		t.TableName, t.TableComment, t.SubTableName, t.SubTableFkName, t.ClassName, t.TplCategory, t.PackageName, t.ModuleName,
		t.BusinessName, t.FunctionName, t.FunctionAuthor, t.GenType, gen.NormalizeTemplateEngine(t.TemplateEngine), normalizeTemplateSetID(t.TemplateSetID), t.GenPath, t.Options, t.Remark, now, t.TableID)
	if err != nil {
		return err
	}
	for _, c := range t.Columns {
		_, err := s.db.ExecContext(ctx, `UPDATE t_gen_table_column SET
			column_comment=?, java_type=?, java_field=?, is_insert=?, is_edit=?, is_list=?, is_query=?,
			query_type=?, html_type=?, dict_type=?, sort=?, update_time=?
			WHERE column_id=?`,
			c.ColumnComment, c.JavaType, c.JavaField, c.IsInsert, c.IsEdit, c.IsList, c.IsQuery,
			c.QueryType, c.HTMLType, c.DictType, c.Sort, now, c.ColumnID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DeleteGenTables(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM t_gen_table WHERE table_id = ?`, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListColumnsByTableID(ctx context.Context, tableID int64) ([]model.GenTableColumn, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT column_id, table_id, column_name, column_comment, column_type, java_type, java_field,
		is_pk, is_increment, is_required, is_insert, is_edit, is_list, is_query, query_type, html_type, dict_type, sort, create_time, update_time
		FROM t_gen_table_column WHERE table_id = ? ORDER BY sort`, tableID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []model.GenTableColumn
	for rows.Next() {
		c, err := scanColumnRow(rows)
		if err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

func (s *Store) BatchPatchCommon(ctx context.Context, tableIDs []int64, patch BatchCommonPatch) error {
	for _, tid := range tableIDs {
		if patch.PackageName != "" {
			if _, err := s.db.ExecContext(ctx, `UPDATE t_gen_table SET package_name=?, update_time=? WHERE table_id=?`, patch.PackageName, nowISO(), tid); err != nil {
				return err
			}
		}
		if patch.ModuleName != "" {
			if _, err := s.db.ExecContext(ctx, `UPDATE t_gen_table SET module_name=?, update_time=? WHERE table_id=?`, patch.ModuleName, nowISO(), tid); err != nil {
				return err
			}
		}
		if patch.FunctionAuthor != "" {
			if _, err := s.db.ExecContext(ctx, `UPDATE t_gen_table SET function_author=?, update_time=? WHERE table_id=?`, patch.FunctionAuthor, nowISO(), tid); err != nil {
				return err
			}
		}
		if patch.SyncParentMenu {
			var opts string
			if err := s.db.QueryRowContext(ctx, `SELECT options FROM t_gen_table WHERE table_id=?`, tid).Scan(&opts); err != nil {
				return err
			}
			m := map[string]any{}
			_ = json.Unmarshal([]byte(opts), &m)
			if m == nil {
				m = map[string]any{}
			}
			if patch.ParentMenuID != nil {
				m["parentMenuId"] = *patch.ParentMenuID
			} else {
				delete(m, "parentMenuId")
			}
			delete(m, "parentMenuName")
			b, _ := json.Marshal(m)
			if _, err := s.db.ExecContext(ctx, `UPDATE t_gen_table SET options=?, update_time=? WHERE table_id=?`, string(b), nowISO(), tid); err != nil {
				return err
			}
		}
	}
	return nil
}

type BatchCommonPatch struct {
	PackageName    string
	ModuleName     string
	FunctionAuthor string
	SyncParentMenu bool
	ParentMenuID   *string
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanGenTableRow(row rowScanner) (model.GenTable, error) {
	var t model.GenTable
	var ct, ut sql.NullString
	err := row.Scan(&t.TableID, &t.DataName, &t.TableName, &t.TableComment, &t.SubTableName, &t.SubTableFkName,
		&t.ClassName, &t.TplCategory, &t.PackageName, &t.ModuleName, &t.BusinessName, &t.FunctionName, &t.FunctionAuthor,
		&t.GenType, &t.TemplateEngine, &t.TemplateSetID, &t.GenPath, &t.Options, &t.Remark, &ct, &ut)
	if err != nil {
		return t, err
	}
	if t.TemplateEngine == "" {
		t.TemplateEngine = gen.TemplateEngineGo
	}
	t.TemplateEngine = gen.NormalizeTemplateEngine(t.TemplateEngine)
	t.TemplateSetID = normalizeTemplateSetID(t.TemplateSetID)
	t.CreateTime = parseTime(ct)
	t.UpdateTime = parseTime(ut)
	return t, nil
}

func scanColumnRow(row rowScanner) (model.GenTableColumn, error) {
	var c model.GenTableColumn
	var ct, ut sql.NullString
	err := row.Scan(&c.ColumnID, &c.TableID, &c.ColumnName, &c.ColumnComment, &c.ColumnType, &c.JavaType, &c.JavaField,
		&c.IsPk, &c.IsIncrement, &c.IsRequired, &c.IsInsert, &c.IsEdit, &c.IsList, &c.IsQuery, &c.QueryType, &c.HTMLType, &c.DictType, &c.Sort, &ct, &ut)
	c.CreateTime = parseTime(ct)
	c.UpdateTime = parseTime(ut)
	return c, err
}

func (s *Store) ReplaceColumns(ctx context.Context, tableID int64, cols []model.GenTableColumn) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM t_gen_table_column WHERE table_id = ?`, tableID); err != nil {
		return err
	}
	for i := range cols {
		cols[i].TableID = tableID
	}
	return s.InsertGenColumns(ctx, cols)
}

func normalizeTemplateSetID(id int64) int64 {
	if id <= 0 {
		return model.BuiltinTemplateSetID
	}
	return id
}
