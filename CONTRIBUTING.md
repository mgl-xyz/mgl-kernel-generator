# Contributing

Thank you for contributing to mgl-kernel-generator.

## Development setup

1. Clone the repository and install Go 1.26+ and Node.js 20+.
2. Run `make dev` for local development (API on `:8090`, Vite on `:5173`).
3. Run `go test ./...` before submitting changes.

## Pull request guidelines

- Keep changes focused; avoid unrelated refactors.
- Preserve API compatibility under `/tool/gen/*` and `/generator/dataSourceConfigurations/*`.
- Preserve JSON response wrappers (`r_code`, `r_page`, `r_rows`) and string snowflake IDs in HTTP JSON.
- Match existing Go and Vue code style in the touched files.
- Update documentation when behavior or configuration changes.

## Templates

The product is **template-driven**; language/framework output is defined by `.tmpl` files, not by the core engine.

- Active templates: `internal/render/templates/go/**/*.tmpl`
- Template variables and extension guide: [docs/templates.md](docs/templates.md)
- Velocity reference (not rendered): `internal/render/templates/vm/`

When changing the default pack, update `internal/gen/export.go` and `OutputFileName` in `internal/gen/context.go` if you add or rename template files.

## Adding a database type

1. Extend `internal/metadata` with a Reader implementation.
2. Add SQL templates under `internal/render/templates/go/sql/` if the default pack should support it.
3. Wire dialect selection in `internal/gen/export.go` (`SqlTemplateForDB`).

## Reporting issues

Include:

- Go version (`go version`)
- Steps to reproduce
- Expected vs actual behavior
- Relevant config (redact passwords and API keys)

## License

By contributing, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).
