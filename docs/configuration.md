# Configuration

Configuration file (YAML). Default path:

```
~/.config/mgl-kernel-generator/config.yaml
```

Override with:

```bash
./bin/mgl-gen -config /path/to/config.yaml
```

Copy the example:

```bash
cp config/config.example.yaml ~/.config/mgl-kernel-generator/config.yaml
```

## Generation defaults

These apply to newly imported tables and batch operations unless overridden per table in the UI.

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `author` | string | `""` | Author name embedded in generated file headers |
| `packageName` | string | `pub.mgl.system` | Base package/name prefix passed into templates (meaning depends on your template pack) |
| `autoRemovePre` | bool | `false` | Strip `tablePrefix` from entity class names |
| `tablePrefix` | string | `sys_` | Table name prefix to remove when `autoRemovePre` is true |

## Server

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `server.addr` | string | `:8090` | HTTP listen address |
| `server.apiKey` | string | `""` | When set, requests must include header `X-API-Key` |

## Storage

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `store.sqlitePath` | string | `~/.config/mgl-kernel-generator/generator.db` | SQLite path for generator metadata |

Supports `~/` prefix expansion.

Docker default: `/data/generator.db` (mount volume `/data`).

## AI (optional)

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `ai.enabled` | bool | `false` | Enable AI features in the UI |
| `ai.impl` | string | `native` | Backend: `native`, `eino`, or `langchaingo` |
| `ai.timeoutSec` | int | `120` | Request timeout in seconds |

Model credentials, base URL, and protocol (OpenAI-compatible / Anthropic) are configured in the web UI under **AI Models**, stored in SQLite — not in this YAML file.

### AI features

- **Column comments** — Suggest field comments from table context
- **Batch chat** — Assist with bulk field configuration during code generation setup

## Example

```yaml
author: Your Name
packageName: pub.mgl.system
autoRemovePre: false
tablePrefix: sys_

server:
  addr: ":8090"
  apiKey: ""

store:
  sqlitePath: ~/.config/mgl-kernel-generator/generator.db

ai:
  enabled: false
  impl: native
  timeoutSec: 120
```

## Environment (Docker)

The official Docker image uses `config/config.docker.yaml` baked in at `/etc/mgl-gen/config.yaml`. Mount `/data` for persistent metadata and override config by mounting your own YAML and passing `-config`.
