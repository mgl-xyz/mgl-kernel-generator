# HTTP API

Base URL: `http://127.0.0.1:8090` (default).

## Response format

Success:

```json
{
  "r_status": true,
  "r_code": 200,
  "r_msg": "操作成功",
  "r_data": { }
}
```

Paginated list:

```json
{
  "r_status": true,
  "r_code": 200,
  "r_rows": [ ],
  "r_total": 0
}
```

Snowflake IDs in JSON bodies and responses use **string** type (`tableId`, `columnId`, `id`, etc.).

## Authentication

When `server.apiKey` is set in config, every request must include:

```
X-API-Key: <your-api-key>
```

## Health

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness check |

## Code generation — `/tool/gen`

| Method | Path | Description |
|--------|------|-------------|
| GET | `/tool/gen/list` | List configured tables (paginated) |
| GET | `/tool/gen/:tableId` | Table detail with columns |
| GET | `/tool/gen/db/list` | List tables in connected datasource |
| GET | `/tool/gen/column/:tableId` | Column list for a table |
| POST | `/tool/gen/importTable` | Import table(s) from datasource |
| PUT | `/tool/gen` | Save table/column config |
| PUT | `/tool/gen/batchCommon` | Batch update common fields |
| DELETE | `/tool/gen/:tableIds` | Remove table(s) |
| GET | `/tool/gen/preview/:tableId` | Preview generated files |
| GET | `/tool/gen/download/:tableId` | Download ZIP for one table |
| GET | `/tool/gen/batchGenCode` | Download ZIP for multiple tables |
| POST | `/tool/gen/generate` | Write code to configured output path |
| GET | `/tool/gen/genCode/:tableId` | Generate to path (single table) |
| GET | `/tool/gen/synchDb/:tableId` | Sync columns from database |
| GET | `/tool/gen/getDataNames` | List datasource names |
| GET | `/tool/gen/templateEngines` | List available template engines |

### AI endpoints — `/tool/gen/ai`

Requires `ai.enabled: true` in config.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/tool/gen/ai/status` | AI service status |
| POST | `/tool/gen/ai/columnComments` | Suggest column comments |
| POST | `/tool/gen/ai/batchChat` | Batch field assistance |
| GET | `/tool/gen/ai/models` | List AI model configs |
| GET | `/tool/gen/ai/models/:id` | Get one model |
| POST | `/tool/gen/ai/models` | Add model |
| PUT | `/tool/gen/ai/models` | Update model |
| DELETE | `/tool/gen/ai/models/:ids` | Delete model(s) |
| GET | `/tool/gen/ai/preference` | Get AI preference |
| PUT | `/tool/gen/ai/preference` | Save AI preference |
| POST | `/tool/gen/ai/models/testConnection` | Test model connection |

## Data sources — `/generator/dataSourceConfigurations`

| Method | Path | Description |
|--------|------|-------------|
| GET | `/generator/dataSourceConfigurations/list` | List datasources |
| GET | `/generator/dataSourceConfigurations/:id` | Get one |
| POST | `/generator/dataSourceConfigurations` | Create |
| PUT | `/generator/dataSourceConfigurations` | Update |
| DELETE | `/generator/dataSourceConfigurations/:ids` | Delete |
| POST | `/generator/dataSourceConfigurations/testConnection` | Test connection |

Supported `dbType` values: `MYSQL`, `POSTGRESQL`, `ORACLE`, `SQLSERVER`.

## Static UI

All non-API paths serve the embedded Vue SPA (`internal/webui/dist`).
