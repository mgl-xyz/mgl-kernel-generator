package metadata

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

var tableIgnorePrefixes = []string{"sj_", "flow_", "gen_"}

type TableMeta struct {
	Name       string
	Comment    string
	CreateTime *time.Time
	UpdateTime *time.Time
	Columns    []ColumnMeta
}

type ColumnMeta struct {
	Name          string
	Comment       string
	Type          string
	Position      int
	PrimaryKey    bool
	AutoIncrement bool
	Nullable      bool
}

type Reader interface {
	ListTables(ctx context.Context) ([]TableMeta, error)
	LoadTable(ctx context.Context, name string) (*TableMeta, error)
	Kind() string
	Close() error
}

func Open(ds *model.DataSourceConfig) (Reader, error) {
	dsn := ds.DSN()
	if dsn == "" {
		return nil, fmt.Errorf("数据源 %s 缺少连接信息", ds.Name)
	}
	switch ds.DbType {
	case model.DbMySQL:
		db, err := sql.Open("mysql", dsn)
		if err != nil {
			return nil, err
		}
		return &mysqlReader{base: base{db: db}}, nil
	case model.DbPostgreSQL:
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			return nil, err
		}
		return &postgresReader{base: base{db: db}}, nil
	default:
		return nil, fmt.Errorf("暂不支持数据库类型 %s（当前支持 MYSQL/POSTGRESQL）", ds.DbType)
	}
}

func TestConnection(ds *model.DataSourceConfig) error {
	r, err := Open(ds)
	if err != nil {
		return err
	}
	defer r.Close()
	switch x := r.(type) {
	case *mysqlReader:
		return x.db.PingContext(context.Background())
	case *postgresReader:
		return x.db.PingContext(context.Background())
	default:
		return fmt.Errorf("unsupported reader")
	}
}

type base struct{ db *sql.DB }

func (b *base) Close() error { return b.db.Close() }

func shouldIgnoreTable(name string) bool {
	lower := strings.ToLower(name)
	for _, p := range tableIgnorePrefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

type mysqlReader struct{ base }

func (m *mysqlReader) Kind() string { return "mysql" }

func (m *mysqlReader) ListTables(ctx context.Context) ([]TableMeta, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT TABLE_NAME, IFNULL(TABLE_COMMENT,''), CREATE_TIME, UPDATE_TIME
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE = 'BASE TABLE'
		ORDER BY CREATE_TIME`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TableMeta
	for rows.Next() {
		var t TableMeta
		var ct, ut sql.NullTime
		if err := rows.Scan(&t.Name, &t.Comment, &ct, &ut); err != nil {
			return nil, err
		}
		if shouldIgnoreTable(t.Name) {
			continue
		}
		if ct.Valid {
			t.CreateTime = &ct.Time
		}
		if ut.Valid {
			t.UpdateTime = &ut.Time
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (m *mysqlReader) LoadTable(ctx context.Context, name string) (*TableMeta, error) {
	var t TableMeta
	var ct, ut sql.NullTime
	err := m.db.QueryRowContext(ctx, `
		SELECT TABLE_NAME, IFNULL(TABLE_COMMENT,''), CREATE_TIME, UPDATE_TIME
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`, name).Scan(&t.Name, &t.Comment, &ct, &ut)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if ct.Valid {
		t.CreateTime = &ct.Time
	}
	if ut.Valid {
		t.UpdateTime = &ut.Time
	}
	cols, err := m.loadColumns(ctx, name)
	if err != nil {
		return nil, err
	}
	t.Columns = cols
	return &t, nil
}

func (m *mysqlReader) loadColumns(ctx context.Context, table string) ([]ColumnMeta, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT COLUMN_NAME, IFNULL(COLUMN_COMMENT,''), COLUMN_TYPE, ORDINAL_POSITION,
			CASE WHEN COLUMN_KEY = 'PRI' THEN 1 ELSE 0 END,
			CASE WHEN EXTRA LIKE '%auto_increment%' THEN 1 ELSE 0 END,
			CASE WHEN IS_NULLABLE = 'YES' THEN 1 ELSE 0 END
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION`, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanColumns(rows)
}

type postgresReader struct{ base }

func (p *postgresReader) Kind() string { return "postgres" }

func (p *postgresReader) ListTables(ctx context.Context) ([]TableMeta, error) {
	rows, err := p.db.QueryContext(ctx, `
		SELECT c.relname, COALESCE(obj_description(c.oid), ''), NULL, NULL
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind = 'r' AND n.nspname = current_schema()
		ORDER BY c.relname`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TableMeta
	for rows.Next() {
		var t TableMeta
		var ct, ut sql.NullTime
		if err := rows.Scan(&t.Name, &t.Comment, &ct, &ut); err != nil {
			return nil, err
		}
		if shouldIgnoreTable(t.Name) {
			continue
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (p *postgresReader) LoadTable(ctx context.Context, name string) (*TableMeta, error) {
	var t TableMeta
	err := p.db.QueryRowContext(ctx, `
		SELECT c.relname, COALESCE(obj_description(c.oid), '')
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind = 'r' AND n.nspname = current_schema() AND c.relname = $1`, name).Scan(&t.Name, &t.Comment)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cols, err := p.loadColumns(ctx, name)
	if err != nil {
		return nil, err
	}
	t.Columns = cols
	return &t, nil
}

func (p *postgresReader) loadColumns(ctx context.Context, table string) ([]ColumnMeta, error) {
	rows, err := p.db.QueryContext(ctx, `
		SELECT a.attname, COALESCE(col_description(a.attrelid, a.attnum), ''), format_type(a.atttypid, a.atttypmod),
			a.attnum,
			CASE WHEN EXISTS (SELECT 1 FROM pg_index i WHERE i.indrelid = a.attrelid AND i.indisprimary AND a.attnum = ANY(i.indkey)) THEN 1 ELSE 0 END,
			CASE WHEN pg_get_serial_sequence($1, a.attname) IS NOT NULL THEN 1 ELSE 0 END,
			CASE WHEN a.attnotnull THEN 0 ELSE 1 END
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relname = $1 AND n.nspname = current_schema() AND a.attnum > 0 AND NOT a.attisdropped
		ORDER BY a.attnum`, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanColumns(rows)
}

type colScanner interface {
	Scan(dest ...any) error
}

func scanColumns(rows *sql.Rows) ([]ColumnMeta, error) {
	var cols []ColumnMeta
	for rows.Next() {
		var c ColumnMeta
		var pk, ai, nullable int
		if err := rows.Scan(&c.Name, &c.Comment, &c.Type, &c.Position, &pk, &ai, &nullable); err != nil {
			return nil, err
		}
		c.PrimaryKey = pk == 1
		c.AutoIncrement = ai == 1
		c.Nullable = nullable == 1
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

func ToGenColumns(meta *TableMeta, tableID int64) []model.GenTableColumn {
	out := make([]model.GenTableColumn, 0, len(meta.Columns))
	for _, c := range meta.Columns {
		col := model.GenTableColumn{
			TableID:       tableID,
			ColumnName:    c.Name,
			ColumnComment: c.Comment,
			ColumnType:    strings.ToLower(c.Type),
			Sort:          c.Position,
			IsPk:          boolFlag(c.PrimaryKey),
			IsIncrement:   boolFlag(c.AutoIncrement),
			IsRequired:    boolFlag(!c.Nullable),
		}
		out = append(out, col)
	}
	return out
}

func boolFlag(v bool) string {
	if v {
		return model.Require
	}
	return "0"
}
