-- mgl-kernel-generator 内置 SQLite 元数据库（对齐 Java t_gen_table / t_gen_table_column / t_data_source_configurations）

CREATE TABLE IF NOT EXISTS t_data_source_configurations (
    id                 INTEGER PRIMARY KEY,
    name               TEXT NOT NULL UNIQUE,
    db_type            TEXT NOT NULL,
    host               TEXT NOT NULL DEFAULT '',
    port               INTEGER NOT NULL DEFAULT 3306,
    database_name      TEXT NOT NULL DEFAULT '',
    username           TEXT NOT NULL DEFAULT '',
    password           TEXT NOT NULL DEFAULT '',
    schema_name        TEXT NOT NULL DEFAULT '',
    connection_timeout INTEGER,
    max_pool_size      INTEGER,
    min_pool_size      INTEGER,
    idle_timeout       INTEGER,
    max_lifetime       INTEGER,
    jdbc_url           TEXT NOT NULL DEFAULT '',
    additional_properties TEXT NOT NULL DEFAULT '',
    enabled            INTEGER NOT NULL DEFAULT 1,
    version            INTEGER NOT NULL DEFAULT 0,
    create_time        TEXT,
    update_time        TEXT
);

CREATE TABLE IF NOT EXISTS t_gen_table (
    table_id         INTEGER PRIMARY KEY,
    data_name        TEXT NOT NULL DEFAULT 'default',
    table_name       TEXT NOT NULL,
    table_comment    TEXT NOT NULL DEFAULT '',
    sub_table_name   TEXT NOT NULL DEFAULT '',
    sub_table_fk_name TEXT NOT NULL DEFAULT '',
    class_name       TEXT NOT NULL,
    tpl_category     TEXT NOT NULL DEFAULT 'crud',
    package_name     TEXT NOT NULL,
    module_name      TEXT NOT NULL,
    business_name    TEXT NOT NULL,
    function_name    TEXT NOT NULL DEFAULT '',
    function_author  TEXT NOT NULL DEFAULT 'bo',
    gen_type         TEXT NOT NULL DEFAULT '0',
    template_engine  TEXT NOT NULL DEFAULT 'go',
    gen_path           TEXT NOT NULL DEFAULT '/',
    options          TEXT NOT NULL DEFAULT '{}',
    remark           TEXT NOT NULL DEFAULT '',
    create_time      TEXT,
    update_time      TEXT,
    UNIQUE(data_name, table_name)
);

CREATE TABLE IF NOT EXISTS t_gen_table_column (
    column_id      INTEGER PRIMARY KEY,
    table_id       INTEGER NOT NULL REFERENCES t_gen_table(table_id) ON DELETE CASCADE,
    column_name    TEXT NOT NULL,
    column_comment TEXT NOT NULL DEFAULT '',
    column_type    TEXT NOT NULL DEFAULT '',
    java_type      TEXT NOT NULL DEFAULT 'String',
    java_field     TEXT NOT NULL,
    is_pk          TEXT NOT NULL DEFAULT '0',
    is_increment   TEXT NOT NULL DEFAULT '0',
    is_required    TEXT NOT NULL DEFAULT '0',
    is_insert      TEXT NOT NULL DEFAULT '0',
    is_edit        TEXT NOT NULL DEFAULT '0',
    is_list        TEXT NOT NULL DEFAULT '0',
    is_query       TEXT NOT NULL DEFAULT '0',
    query_type     TEXT NOT NULL DEFAULT 'EQ',
    html_type      TEXT NOT NULL DEFAULT 'input',
    dict_type      TEXT NOT NULL DEFAULT '',
    sort           INTEGER NOT NULL DEFAULT 0,
    create_time    TEXT,
    update_time    TEXT
);

CREATE INDEX IF NOT EXISTS idx_gen_column_table ON t_gen_table_column(table_id);

CREATE TABLE IF NOT EXISTS t_ai_model (
    id           INTEGER PRIMARY KEY,
    name         TEXT NOT NULL,
    protocol     TEXT NOT NULL DEFAULT 'openai',
    base_url     TEXT NOT NULL DEFAULT '',
    api_key      TEXT NOT NULL DEFAULT '',
    role         TEXT NOT NULL DEFAULT 'general',
    enabled      INTEGER NOT NULL DEFAULT 1,
    is_default   INTEGER NOT NULL DEFAULT 0,
    sort_order   INTEGER NOT NULL DEFAULT 0,
    remark       TEXT NOT NULL DEFAULT '',
    create_time  TEXT,
    update_time  TEXT
);

CREATE TABLE IF NOT EXISTS t_ai_preference (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    selection_mode  TEXT NOT NULL DEFAULT 'auto',
    fixed_model_id  INTEGER,
    update_time     TEXT
);

INSERT OR IGNORE INTO t_ai_preference (id, selection_mode) VALUES (1, 'auto');

CREATE TABLE IF NOT EXISTS t_template_set (
    id           INTEGER PRIMARY KEY,
    code         TEXT NOT NULL UNIQUE,
    name         TEXT NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    is_builtin   INTEGER NOT NULL DEFAULT 0,
    is_default   INTEGER NOT NULL DEFAULT 0,
    enabled      INTEGER NOT NULL DEFAULT 1,
    sort_order   INTEGER NOT NULL DEFAULT 0,
    create_time  TEXT,
    update_time  TEXT
);

CREATE TABLE IF NOT EXISTS t_template_file (
    id           INTEGER PRIMARY KEY,
    set_id       INTEGER NOT NULL REFERENCES t_template_set(id) ON DELETE CASCADE,
    part_key     TEXT NOT NULL DEFAULT '',
    file_path    TEXT NOT NULL,
    tpl_category TEXT NOT NULL DEFAULT 'all',
    sql_db_kind  TEXT NOT NULL DEFAULT '',
    content      TEXT NOT NULL DEFAULT '',
    create_time  TEXT,
    update_time  TEXT,
    UNIQUE(set_id, file_path)
);

CREATE INDEX IF NOT EXISTS idx_template_file_set ON t_template_file(set_id);
