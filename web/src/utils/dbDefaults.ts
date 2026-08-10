export type DbTypeKey = 'MYSQL' | 'POSTGRESQL' | 'ORACLE' | 'SQLSERVER';

export interface DbTypePreset {
  label: string;
  host: string;
  port: number;
  username: string;
  schemaName: string;
  showSchema: boolean;
  databasePlaceholder: string;
  jdbcPlaceholder: string;
}

export const DB_TYPE_PRESETS: Record<DbTypeKey, DbTypePreset> = {
  MYSQL: {
    label: 'MySQL',
    host: '127.0.0.1',
    port: 3306,
    username: 'root',
    schemaName: '',
    showSchema: false,
    databasePlaceholder: 'database_name',
    jdbcPlaceholder: 'jdbc:mysql://127.0.0.1:3306/database_name?...'
  },
  POSTGRESQL: {
    label: 'PostgreSQL',
    host: '127.0.0.1',
    port: 5432,
    username: 'postgres',
    schemaName: 'public',
    showSchema: true,
    databasePlaceholder: 'postgres',
    jdbcPlaceholder: 'jdbc:postgresql://127.0.0.1:5432/postgres'
  },
  ORACLE: {
    label: 'Oracle',
    host: '127.0.0.1',
    port: 1521,
    username: 'system',
    schemaName: '',
    showSchema: true,
    databasePlaceholder: 'ORCL',
    jdbcPlaceholder: 'jdbc:oracle:thin:@127.0.0.1:1521:ORCL'
  },
  SQLSERVER: {
    label: 'SQL Server',
    host: '127.0.0.1',
    port: 1433,
    username: 'sa',
    schemaName: 'dbo',
    showSchema: true,
    databasePlaceholder: 'master',
    jdbcPlaceholder: 'jdbc:sqlserver://127.0.0.1:1433;databaseName=master'
  }
};

export const DB_TYPE_OPTIONS = (Object.keys(DB_TYPE_PRESETS) as DbTypeKey[]).map((value) => ({
  value,
  label: DB_TYPE_PRESETS[value].label
}));

/** 当前后端已支持连接的数据库类型 */
export const SUPPORTED_DB_TYPE_OPTIONS = DB_TYPE_OPTIONS.filter((o) =>
  (['MYSQL', 'POSTGRESQL'] as DbTypeKey[]).includes(o.value)
);

export function getDbTypePreset(dbType: string): DbTypePreset {
  const key = dbType as DbTypeKey;
  return DB_TYPE_PRESETS[key] ?? DB_TYPE_PRESETS.MYSQL;
}

export interface DataSourceForm {
  id?: string | number;
  name: string;
  dbType: string;
  host: string;
  port: number;
  databaseName: string;
  username: string;
  password: string;
  schemaName: string;
  jdbcUrl: string;
  enabled: boolean;
}

export function createEmptyForm(dbType: DbTypeKey = 'MYSQL'): DataSourceForm {
  const form: DataSourceForm = {
    id: undefined,
    name: '',
    dbType,
    host: '',
    port: 0,
    databaseName: '',
    username: '',
    password: '',
    schemaName: '',
    jdbcUrl: '',
    enabled: true
  };
  applyDbTypeDefaults(form, dbType);
  return form;
}

/** 切换数据库类型时写入连接相关默认值（保留名称、密码、库名）。 */
export function applyDbTypeDefaults(form: DataSourceForm, dbType: string, opts?: { clearJdbc?: boolean }) {
  const preset = getDbTypePreset(dbType);
  form.dbType = dbType;
  form.host = preset.host;
  form.port = preset.port;
  form.username = preset.username;
  form.schemaName = preset.schemaName;
  if (opts?.clearJdbc !== false) {
    form.jdbcUrl = '';
  }
}
