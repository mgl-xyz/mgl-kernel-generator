package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

var allowedTablePatchFields = map[string]string{
	"tableComment":   "table_comment",
	"className":      "class_name",
	"tplCategory":    "tpl_category",
	"packageName":    "package_name",
	"moduleName":     "module_name",
	"businessName":   "business_name",
	"functionName":   "function_name",
	"functionAuthor": "function_author",
}

var allowedColumnPatchFields = map[string]string{
	"columnComment": "column_comment",
	"javaType":      "java_type",
	"javaField":     "java_field",
	"isInsert":      "is_insert",
	"isEdit":        "is_edit",
	"isList":        "is_list",
	"isQuery":       "is_query",
	"queryType":     "query_type",
	"htmlType":      "html_type",
	"dictType":      "dict_type",
}

// ApplyAIBatchPatch 应用 AI 批量补丁；返回修改的表数、字段数。
func (s *Store) ApplyAIBatchPatch(
	ctx context.Context,
	tablePatches []map[string]any,
	columnPatches []map[string]any,
	allowedTableIDs map[int64]struct{},
	allowedColumnIDs map[int64]int64,
) (tablesPatched int, columnsPatched int, err error) {
	now := nowISO()
	patchedTables := map[int64]struct{}{}

	for _, p := range tablePatches {
		tid, ok := patchInt64(p, "tableId")
		if !ok {
			continue
		}
		if _, ok := allowedTableIDs[tid]; !ok {
			continue
		}
		fields, _ := p["fields"].(map[string]any)
		if len(fields) == 0 {
			continue
		}
		applied, err := s.applyTablePatch(ctx, tid, fields, now)
		if err != nil {
			return tablesPatched, columnsPatched, err
		}
		if applied {
			patchedTables[tid] = struct{}{}
		}
	}

	for _, p := range columnPatches {
		cid, ok := patchInt64(p, "columnId")
		if !ok {
			continue
		}
		tid, ok := allowedColumnIDs[cid]
		if !ok {
			continue
		}
		if _, ok := allowedTableIDs[tid]; !ok {
			continue
		}
		fields, _ := p["fields"].(map[string]any)
		if len(fields) == 0 {
			continue
		}
		applied, err := s.applyColumnPatch(ctx, cid, fields, now)
		if err != nil {
			return tablesPatched, columnsPatched, err
		}
		if applied {
			columnsPatched++
			patchedTables[tid] = struct{}{}
		}
	}

	return len(patchedTables), columnsPatched, nil
}

func (s *Store) applyTablePatch(ctx context.Context, tableID int64, fields map[string]any, now string) (bool, error) {
	applied := false
	for key, val := range fields {
		if key == "parentMenuId" {
			if err := s.patchParentMenuID(ctx, tableID, fmt.Sprint(val), now); err != nil {
				return applied, err
			}
			applied = true
			continue
		}
		col, ok := allowedTablePatchFields[key]
		if !ok {
			continue
		}
		q := fmt.Sprintf("UPDATE t_gen_table SET %s=?, update_time=? WHERE table_id=?", col)
		if _, err := s.db.ExecContext(ctx, q, fmt.Sprint(val), now, tableID); err != nil {
			return applied, err
		}
		applied = true
	}
	return applied, nil
}

func (s *Store) patchParentMenuID(ctx context.Context, tableID int64, parentMenuID string, now string) error {
	var opts string
	if err := s.db.QueryRowContext(ctx, `SELECT options FROM t_gen_table WHERE table_id=?`, tableID).Scan(&opts); err != nil {
		return err
	}
	m := map[string]any{}
	_ = json.Unmarshal([]byte(opts), &m)
	if m == nil {
		m = map[string]any{}
	}
	parentMenuID = strings.TrimSpace(parentMenuID)
	if parentMenuID == "" {
		delete(m, "parentMenuId")
	} else {
		m["parentMenuId"] = parentMenuID
	}
	delete(m, "parentMenuName")
	b, _ := json.Marshal(m)
	_, err := s.db.ExecContext(ctx, `UPDATE t_gen_table SET options=?, update_time=? WHERE table_id=?`, string(b), now, tableID)
	return err
}

func (s *Store) applyColumnPatch(ctx context.Context, columnID int64, fields map[string]any, now string) (bool, error) {
	applied := false
	for key, val := range fields {
		col, ok := allowedColumnPatchFields[key]
		if !ok {
			continue
		}
		q := fmt.Sprintf("UPDATE t_gen_table_column SET %s=?, update_time=? WHERE column_id=?", col)
		if _, err := s.db.ExecContext(ctx, q, fmt.Sprint(val), now, columnID); err != nil {
			return applied, err
		}
		applied = true
	}
	return applied, nil
}

func patchInt64(m map[string]any, key string) (int64, bool) {
	v, ok := m[key]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	case string:
		if n == "" {
			return 0, false
		}
		id, err := strconv.ParseInt(n, 10, 64)
		return id, err == nil
	default:
		return 0, false
	}
}
