package store

import (
	"context"
	"database/sql"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

func (s *Store) ListDataSources(ctx context.Context, q DataSourceQuery, pageNo, pageSize int) ([]model.DataSourceConfig, int64, error) {
	where := "1=1"
	args := []any{}
	if q.Name != "" {
		where += " AND name LIKE ?"
		args = append(args, like(q.Name))
	}
	var total int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM t_data_source_configurations WHERE "+where, args...).Scan(&total); err != nil {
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
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, db_type, host, port, database_name, username, password, schema_name,
		connection_timeout, max_pool_size, min_pool_size, idle_timeout, max_lifetime, jdbc_url, additional_properties, enabled, version, create_time, update_time
		FROM t_data_source_configurations WHERE `+where+` ORDER BY id ASC LIMIT ? OFFSET ?`, argsPage...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var list []model.DataSourceConfig
	for rows.Next() {
		d, err := scanDataSource(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, d)
	}
	return list, total, rows.Err()
}

type DataSourceQuery struct {
	Name string
}

func (s *Store) GetDataSourceByID(ctx context.Context, id int64) (*model.DataSourceConfig, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, db_type, host, port, database_name, username, password, schema_name,
		connection_timeout, max_pool_size, min_pool_size, idle_timeout, max_lifetime, jdbc_url, additional_properties, enabled, version, create_time, update_time
		FROM t_data_source_configurations WHERE id = ?`, id)
	d, err := scanDataSource(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Store) GetDataSourceByName(ctx context.Context, name string) (*model.DataSourceConfig, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, db_type, host, port, database_name, username, password, schema_name,
		connection_timeout, max_pool_size, min_pool_size, idle_timeout, max_lifetime, jdbc_url, additional_properties, enabled, version, create_time, update_time
		FROM t_data_source_configurations WHERE name = ?`, name)
	d, err := scanDataSource(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Store) ListDataSourceNames(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM t_data_source_configurations WHERE enabled = 1 ORDER BY name`)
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

func (s *Store) InsertDataSource(ctx context.Context, d *model.DataSourceConfig) error {
	id, err := s.NextID(ctx)
	if err != nil {
		return err
	}
	d.ID = id
	now := nowISO()
	en := 0
	if d.Enabled {
		en = 1
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO t_data_source_configurations (
		id, name, db_type, host, port, database_name, username, password, schema_name,
		connection_timeout, max_pool_size, min_pool_size, idle_timeout, max_lifetime, jdbc_url, additional_properties, enabled, version, create_time, update_time
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		d.ID, d.Name, string(d.DbType), d.Host, d.Port, d.DatabaseName, d.Username, d.Password, d.SchemaName,
		d.ConnectionTimeout, d.MaxPoolSize, d.MinPoolSize, d.IdleTimeout, d.MaxLifetime, d.JdbcURL, d.AdditionalProperties, en, d.Version, now, now)
	return err
}

func (s *Store) UpdateDataSource(ctx context.Context, d *model.DataSourceConfig) error {
	now := nowISO()
	en := 0
	if d.Enabled {
		en = 1
	}
	_, err := s.db.ExecContext(ctx, `UPDATE t_data_source_configurations SET
		name=?, db_type=?, host=?, port=?, database_name=?, username=?, password=?, schema_name=?,
		connection_timeout=?, max_pool_size=?, min_pool_size=?, idle_timeout=?, max_lifetime=?, jdbc_url=?, additional_properties=?, enabled=?, version=version+1, update_time=?
		WHERE id=?`,
		d.Name, string(d.DbType), d.Host, d.Port, d.DatabaseName, d.Username, d.Password, d.SchemaName,
		d.ConnectionTimeout, d.MaxPoolSize, d.MinPoolSize, d.IdleTimeout, d.MaxLifetime, d.JdbcURL, d.AdditionalProperties, en, now, d.ID)
	return err
}

func (s *Store) DeleteDataSources(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM t_data_source_configurations WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return nil
}

func scanDataSource(row rowScanner) (model.DataSourceConfig, error) {
	var d model.DataSourceConfig
	var dbType string
	var en int
	var ct, ut sql.NullString
	err := row.Scan(&d.ID, &d.Name, &dbType, &d.Host, &d.Port, &d.DatabaseName, &d.Username, &d.Password, &d.SchemaName,
		&d.ConnectionTimeout, &d.MaxPoolSize, &d.MinPoolSize, &d.IdleTimeout, &d.MaxLifetime, &d.JdbcURL, &d.AdditionalProperties, &en, &d.Version, &ct, &ut)
	d.DbType = model.DbType(dbType)
	d.Enabled = en == 1
	d.CreateTime = parseTime(ct)
	d.UpdateTime = parseTime(ut)
	return d, err
}
