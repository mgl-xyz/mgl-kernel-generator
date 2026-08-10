package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/mgl-ee/mgl-kernel-generator/internal/config"
	"github.com/mgl-ee/mgl-kernel-generator/internal/id"
)

//go:embed schema.sql
var schemaFS embed.FS

type Store struct {
	db *sql.DB
}

func Open(cfg *config.Config) (*Store, error) {
	path := cfg.Store.SQLitePath
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	data, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	if _, err = s.db.Exec(string(data)); err != nil {
		return err
	}
	if err := s.ensureColumn("t_gen_table", "template_engine", "TEXT NOT NULL DEFAULT 'go'"); err != nil {
		return err
	}
	if err := s.ensureColumn("t_ai_model", "protocol", "TEXT NOT NULL DEFAULT 'openai'"); err != nil {
		return err
	}
	if err := s.migrateTemplateEngineToGo(); err != nil {
		return err
	}
	if err := s.ensureColumn("t_gen_table", "template_set_id", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return err
	}
	return s.seedBuiltinTemplateSet()
}

// migrateTemplateEngineToGo 历史库可能残留 vm；当前仅支持 go 模板。
func (s *Store) migrateTemplateEngineToGo() error {
	_, err := s.db.Exec(`
		UPDATE t_gen_table
		SET template_engine = 'go'
		WHERE template_engine IS NULL OR TRIM(template_engine) = '' OR template_engine <> 'go'`)
	return err
}

func (s *Store) ensureColumn(table, column, ddl string) error {
	var n int
	q := fmt.Sprintf(`SELECT COUNT(*) FROM pragma_table_info('%s') WHERE name = '%s'`, table, column)
	if err := s.db.QueryRow(q).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := s.db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + ddl)
	return err
}

func (s *Store) NextID(ctx context.Context) (int64, error) {
	_ = ctx
	return id.Next(), nil
}

func nowISO() string { return time.Now().UTC().Format(time.RFC3339) }

func parseTime(s sql.NullString) *time.Time {
	if !s.Valid || s.String == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s.String)
	if err != nil {
		return nil
	}
	return &t
}

func nullStr(p *time.Time) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: p.Format(time.RFC3339), Valid: true}
}

func like(s string) string { return "%" + s + "%" }

func pageSlice[T any](all []T, pageNo, pageSize int) []T {
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageNo <= 0 {
		pageNo = 1
	}
	start := (pageNo - 1) * pageSize
	if start >= len(all) {
		return nil
	}
	end := start + pageSize
	if end > len(all) {
		end = len(all)
	}
	return all[start:end]
}

func totalPage(total int64, pageSize int) int64 {
	if pageSize <= 0 {
		return 0
	}
	return (total + int64(pageSize) - 1) / int64(pageSize)
}

func fmtErr(op string, err error) error {
	return fmt.Errorf("%s: %w", op, err)
}
