---
name: mgl-kernel-generator
description: Template-driven code generator from DB metadata (Go binary, embedded Web UI). Output language/stack is defined by .tmpl files. Use in mgl-kernel-generator repo or when user mentions mgl-gen.
---

# mgl-kernel-generator

## Overview

- **Template-driven**: Go `text/template` + table/column metadata; bundled Java/Vue/TS/SQL is one default pack
- **Standalone binary**: `go:embed` serves `internal/webui/dist` (built from `web/`)
- **Online mode only**: HTTP server with Web UI + REST API on one port

## Build & run

```bash
make build
./bin/mgl-gen
# http://127.0.0.1:8090

make dev
# API :8090  Web :5173
```

## Architecture

| Component | Path |
|-----------|------|
| Web UI source | `web/` |
| Embedded static | `internal/webui/` |
| API | `internal/api/` (`/tool/gen`, `/generator/dataSourceConfigurations`) |
| SQLite schema | `internal/store/schema.sql` |
| Templates | `internal/render/templates/go/`, reference `templates/vm/` |

## Template sync

Refresh Go templates from Velocity reference files:

```bash
go run ./scripts/vm2tmpl/ -src internal/render/templates/vm -dst internal/render/templates/go
```

Import updated `.vm` from upstream, then run vm2tmpl and `make build-go`.

## Docs

- README.md, README.zh-CN.md, CONTRIBUTING.md, docs/templates.md, docs/configuration.md, docs/api.md
