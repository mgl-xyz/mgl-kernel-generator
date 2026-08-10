# mgl-kernel-generator

A **template-driven** code generator: connect a database, import table metadata, render source files with Go `text/template`. Output language and framework are **not fixed** — write or swap templates to target anything.

中文文档：[README.zh-CN.md](README.zh-CN.md)

[![Docker](https://github.com/mgl-ee/mgl-kernel-generator/actions/workflows/docker.yml/badge.svg)](https://github.com/mgl-ee/mgl-kernel-generator/actions/workflows/docker.yml)

## What it is

| Layer | Role |
|-------|------|
| **Metadata** | SQLite stores per-table/column config; business DBs supply schema via JDBC-style connections |
| **Context** | Table name, columns, types, PK, query/list/edit flags, tree-table options, package names, etc. |
| **Templates** | Go `text/template` (`.tmpl`) — you control syntax, file layout, and target stack |
| **Delivery** | Preview, ZIP download, or write to a path — via embedded Web UI + REST API |

The repo ships a **default template pack** (Java, MyBatis XML, Vue, TypeScript, SQL). That is bundled convenience, not a product boundary. Rust, Kotlin, Python, PHP, or plain SQL-only output works the same way once templates exist.

See [docs/templates.md](docs/templates.md) for template variables and how to add a new pack.

## Features

- **Single Go binary** — management UI embedded (`go:embed`)
- **Multi-datasource** — MySQL, PostgreSQL, Oracle, SQL Server
- **CRUD & tree-table** template categories (category affects which templates run)
- **Partial export** — pick which template groups to generate
- **Optional AI** — column comment hints, batch field assistance

## Requirements

- Go 1.26+ (build from source) or [Docker](#docker)
- Node.js 20+ (frontend build / dev only)

## Quick start

```bash
git clone https://github.com/mgl-ee/mgl-kernel-generator.git
cd mgl-kernel-generator

make dev    # API :8090, Vite :5173 → http://127.0.0.1:5173
make build  # embed UI → bin/mgl-gen
./bin/mgl-gen   # http://127.0.0.1:8090
```

Workflow: add datasource → import tables → adjust columns in UI → preview / download.

## Bundled template pack (default)

Out of the box, these templates are registered:

| Template path | Typical output |
|---------------|----------------|
| `go/java/*.java.tmpl` | Layered Java sources |
| `go/xml/mapper.xml.tmpl` | MyBatis mapper XML |
| `go/sql/**/*.tmpl` | SQL scripts (per DB dialect) |
| `go/ts/*.ts.tmpl` | TypeScript API/types |
| `go/vue/*.vue.tmpl` | Vue admin pages |

Replace or extend files under `internal/render/templates/go/` and register them in `internal/gen/export.go` / `OutputFileName` in `internal/gen/context.go`.

## Configuration

```bash
mkdir -p ~/.config/mgl-kernel-generator
cp config/config.example.yaml ~/.config/mgl-kernel-generator/config.yaml
```

| Item | Default |
|------|---------|
| Config | `~/.config/mgl-kernel-generator/config.yaml` |
| SQLite | `~/.config/mgl-kernel-generator/generator.db` |
| Listen | `:8090` |

[docs/configuration.md](docs/configuration.md) · `./bin/mgl-gen -config /path/to/config.yaml`

## Docker

```bash
docker build -t mgl-kernel-generator:local .
docker run --rm -p 8090:8090 -v mgl-gen-data:/data mgl-kernel-generator:local
```

Image: `ghcr.io/mgl-ee/mgl-kernel-generator:latest` (on tag / default branch push).

## Project layout

| Path | Description |
|------|-------------|
| `cmd/mgl-gen/` | Server entry |
| `web/` | Management UI (Vue 3) |
| `internal/render/templates/go/` | Active templates |
| `internal/render/templates/vm/` | Legacy Velocity reference (not rendered) |
| `internal/gen/` | Template list, output paths, render context |
| `internal/metadata/` | DB schema readers |

## API

- `/tool/gen/*` — generation
- `/generator/dataSourceConfigurations/*` — datasources
- `/health`

[docs/api.md](docs/api.md)

## Development

```bash
make dev
make build
go test ./...
```

Refresh Go templates from Velocity references (optional maintenance):

```bash
go run ./scripts/vm2tmpl/ -src internal/render/templates/vm -dst internal/render/templates/go
```

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md)

## License

[Apache License 2.0](LICENSE).
