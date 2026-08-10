package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

func (s *Store) ListAIModels(ctx context.Context) ([]model.AIModel, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, model_id, protocol, base_url, api_key, role, enabled, is_default, sort_order, remark, create_time, update_time
		FROM t_ai_model ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, fmtErr("list ai_model", err)
	}
	defer rows.Close()
	var list []model.AIModel
	for rows.Next() {
		m, err := scanAIModel(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (s *Store) GetAIModel(ctx context.Context, id int64) (*model.AIModel, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, model_id, protocol, base_url, api_key, role, enabled, is_default, sort_order, remark, create_time, update_time
		FROM t_ai_model WHERE id = ?`, id)
	m, err := scanAIModel(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmtErr("get ai_model", err)
	}
	return &m, nil
}

func (s *Store) GetDefaultAIModel(ctx context.Context) (*model.AIModel, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, model_id, protocol, base_url, api_key, role, enabled, is_default, sort_order, remark, create_time, update_time
		FROM t_ai_model WHERE enabled = 1 AND is_default = 1 ORDER BY sort_order ASC, id ASC LIMIT 1`)
	m, err := scanAIModel(row)
	if err == nil {
		return &m, nil
	}
	if err != sql.ErrNoRows {
		return nil, fmtErr("get default ai_model", err)
	}
	row = s.db.QueryRowContext(ctx, `SELECT id, name, model_id, protocol, base_url, api_key, role, enabled, is_default, sort_order, remark, create_time, update_time
		FROM t_ai_model WHERE enabled = 1 ORDER BY sort_order ASC, id ASC LIMIT 1`)
	m, err = scanAIModel(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmtErr("get first ai_model", err)
	}
	return &m, nil
}

func (s *Store) GetAIModelByRole(ctx context.Context, role string) (*model.AIModel, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, model_id, protocol, base_url, api_key, role, enabled, is_default, sort_order, remark, create_time, update_time
		FROM t_ai_model WHERE enabled = 1 AND role = ? ORDER BY sort_order ASC, id ASC LIMIT 1`, role)
	m, err := scanAIModel(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmtErr("get ai_model by role", err)
	}
	return &m, nil
}

func (s *Store) InsertAIModel(ctx context.Context, m *model.AIModel) error {
	id, err := s.NextID(ctx)
	if err != nil {
		return err
	}
	m.ID = id
	now := nowISO()
	if m.IsDefault {
		if _, err := s.db.ExecContext(ctx, `UPDATE t_ai_model SET is_default = 0`); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO t_ai_model (id, name, model_id, protocol, base_url, api_key, role, enabled, is_default, sort_order, remark, create_time, update_time)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.ID, m.Name, m.ModelID, m.Protocol, m.BaseURL, m.APIKey, m.Role, boolInt(m.Enabled), boolInt(m.IsDefault), m.SortOrder, m.Remark, now, now)
	return err
}

func (s *Store) UpdateAIModel(ctx context.Context, m *model.AIModel) error {
	now := nowISO()
	if m.IsDefault {
		if _, err := s.db.ExecContext(ctx, `UPDATE t_ai_model SET is_default = 0 WHERE id <> ?`, m.ID); err != nil {
			return err
		}
	}
	res, err := s.db.ExecContext(ctx, `UPDATE t_ai_model SET name=?, model_id=?, protocol=?, base_url=?, api_key=?, role=?, enabled=?, is_default=?, sort_order=?, remark=?, update_time=? WHERE id=?`,
		m.Name, m.ModelID, m.Protocol, m.BaseURL, m.APIKey, m.Role, boolInt(m.Enabled), boolInt(m.IsDefault), m.SortOrder, m.Remark, now, m.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("ai_model %d not found", m.ID)
	}
	return nil
}

func (s *Store) DeleteAIModels(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM t_ai_model WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) GetAIPreference(ctx context.Context) (*model.AIPreference, error) {
	row := s.db.QueryRowContext(ctx, `SELECT selection_mode, fixed_model_id, update_time FROM t_ai_preference WHERE id = 1`)
	var pref model.AIPreference
	var fixed sql.NullInt64
	var ut sql.NullString
	if err := row.Scan(&pref.SelectionMode, &fixed, &ut); err != nil {
		return nil, fmtErr("get ai_preference", err)
	}
	if fixed.Valid {
		v := fixed.Int64
		pref.FixedModelID = &v
	}
	pref.UpdateTime = parseTime(ut)
	if pref.SelectionMode == "" {
		pref.SelectionMode = model.AISelectionAuto
	}
	return &pref, nil
}

func (s *Store) SaveAIPreference(ctx context.Context, pref *model.AIPreference) error {
	mode := pref.SelectionMode
	if mode == "" {
		mode = model.AISelectionAuto
	}
	var fixed any
	if pref.FixedModelID != nil {
		fixed = *pref.FixedModelID
	}
	now := nowISO()
	_, err := s.db.ExecContext(ctx, `INSERT INTO t_ai_preference (id, selection_mode, fixed_model_id, update_time) VALUES (1,?,?,?)
		ON CONFLICT(id) DO UPDATE SET selection_mode=excluded.selection_mode, fixed_model_id=excluded.fixed_model_id, update_time=excluded.update_time`,
		mode, fixed, now)
	return err
}

func scanAIModel(row rowScanner) (model.AIModel, error) {
	var m model.AIModel
	var enabled, isDefault int
	var ct, ut sql.NullString
	err := row.Scan(&m.ID, &m.Name, &m.ModelID, &m.Protocol, &m.BaseURL, &m.APIKey, &m.Role, &enabled, &isDefault, &m.SortOrder, &m.Remark, &ct, &ut)
	if err != nil {
		return m, err
	}
	m.Enabled = enabled != 0
	m.IsDefault = isDefault != 0
	m.CreateTime = parseTime(ct)
	m.UpdateTime = parseTime(ut)
	if m.Role == "" {
		m.Role = model.AIModelRoleGeneral
	}
	if m.Protocol == "" {
		m.Protocol = model.AIProtocolOpenAI
	}
	return m, nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
