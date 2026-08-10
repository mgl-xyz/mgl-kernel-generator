package model

import "time"

// DbType 对齐 pub.mgl.kernel.mybatis.type.DbTypeEnum。
type DbType string

const (
	DbMySQL      DbType = "MYSQL"
	DbPostgreSQL DbType = "POSTGRESQL"
	DbOracle     DbType = "ORACLE"
	DbSQLServer  DbType = "SQLSERVER"
)

// DataSourceConfig 对齐 t_data_source_configurations。
type DataSourceConfig struct {
	ID                   int64      `json:"id,string"`
	Name                 string     `json:"name"`
	DbType               DbType     `json:"dbType"`
	Host                 string     `json:"host"`
	Port                 int64      `json:"port"`
	DatabaseName         string     `json:"databaseName"`
	Username             string     `json:"username"`
	Password             string     `json:"password"`
	SchemaName           string     `json:"schemaName,omitempty"`
	ConnectionTimeout    int64      `json:"connectionTimeout,omitempty"`
	MaxPoolSize          int64      `json:"maxPoolSize,omitempty"`
	MinPoolSize          int64      `json:"minPoolSize,omitempty"`
	IdleTimeout          int64      `json:"idleTimeout,omitempty"`
	MaxLifetime          int64      `json:"maxLifetime,omitempty"`
	JdbcURL              string     `json:"jdbcUrl,omitempty"`
	AdditionalProperties string     `json:"additionalProperties,omitempty"`
	Enabled              bool       `json:"enabled"`
	Version              int64      `json:"version,omitempty"`
	CreateTime           *time.Time `json:"createTime,omitempty"`
	UpdateTime           *time.Time `json:"updateTime,omitempty"`
}

func (d *DataSourceConfig) DSN() string {
	if d.JdbcURL != "" {
		return d.JdbcURL
	}
	switch d.DbType {
	case DbMySQL:
		return buildMySQLDSN(d.Host, d.Port, d.DatabaseName, d.Username, d.Password)
	case DbPostgreSQL:
		return buildPostgresDSN(d.Host, d.Port, d.DatabaseName, d.Username, d.Password, d.SchemaName)
	case DbSQLServer:
		return buildSQLServerDSN(d.Host, d.Port, d.DatabaseName, d.Username, d.Password)
	default:
		return ""
	}
}

func buildMySQLDSN(host string, port int64, db, user, pass string) string {
	return user + ":" + pass + "@tcp(" + host + ":" + itoa(port) + ")/" + db + "?charset=utf8mb4&parseTime=true&loc=Local"
}

func buildPostgresDSN(host string, port int64, db, user, pass, schema string) string {
	s := "postgres://" + user + ":" + pass + "@" + host + ":" + itoa(port) + "/" + db + "?sslmode=disable"
	if schema != "" {
		s += "&search_path=" + schema
	}
	return s
}

func buildSQLServerDSN(host string, port int64, db, user, pass string) string {
	return "sqlserver://" + user + ":" + pass + "@" + host + ":" + itoa(port) + "?database=" + db
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		digits = append([]byte{'-'}, digits...)
	}
	return string(digits)
}
