# Templates

The generator is **template-driven**. It reads table/column metadata from your database and passes a structured context into Go `text/template` files. The engine does not hard-code Java, Vue, or any other language — those are just the **default bundled templates**.

## How rendering works

```
Business DB schema  →  import & edit in UI  →  SQLite metadata
                                                    ↓
                                          gen.PrepareContext()
                                                    ↓
                              text/template (.tmpl) + template funcs
                                                    ↓
                                    preview / ZIP / write to disk
```

Runtime templates live in `internal/render/templates/go/` and are embedded at build time (`//go:embed templates/**`).

## Template context

Each template receives a root object (see `internal/render/godata.go`) with fields such as:

| Field | Meaning |
|-------|---------|
| `TableName` | Database table name |
| `ClassName` / `ClassNameLower` | Entity class name (derived from table name + options) |
| `ModuleName` / `BusinessName` | Module and business segment names |
| `PackageName` / `BasePackage` | From config / per-table settings |
| `Columns` | Slice of column metadata (type, comment, query/list/edit flags, dict, HTML widget, …) |
| `PkColumn` | Primary key column |
| `Table` | Full table model (template category, gen path, menu IDs, tree fields, …) |
| `TplCategory` | `crud` or tree-table mode |

Inside `{{range .Columns}}`, each item exposes column fields (`ColumnName`, `JavaType`, `JavaField`, `Query`, `List`, `Edit`, `DictType`, `HTMLType`, …).

Helper functions are registered in `internal/render/godata.go` and `internal/render/templatefuncs.go` (e.g. `isSuperColumn`, `crud`, `tree`, type mapping helpers). Add new funcs there when templates need shared logic.

## Default template pack

Registered in `internal/gen/export.go` (`baseTemplatesGo`):

- Backend-style: `go/java/*.java.tmpl`, `go/xml/mapper.xml.tmpl`
- SQL: `go/sql/sql.tmpl` and dialect variants under `go/sql/{oracle,postgres,sqlserver}/`
- Frontend-style: `go/ts/*.ts.tmpl`, `go/vue/*.vue.tmpl`

Tree-table mode swaps the Vue template for `go/vue/index-tree.vue.tmpl`.

This list is **configuration in code**, not a platform limit. It defines which files run for the stock UI export checkboxes.

## Adding templates for another language or stack

1. **Create `.tmpl` files** under `internal/render/templates/go/`, e.g. `go/rust/handler.rs.tmpl`.
2. **Register the template** in `baseTemplatesGo()` (or a new resolver if you introduce template packs).
3. **Map output path** in `OutputFileName()` (`internal/gen/context.go`) so ZIP / disk write uses the right relative path.
4. **Optional — export UI**: add a part key in `exportPartsMeta` and `TemplatePartKey()` (`internal/gen/export.go`) so the Web UI can toggle that file group.
5. **Rebuild**: `make build` (templates are embedded).

Minimal example template:

```gotemplate
// generated {{.Datetime}} — {{.Author}}
// table: {{.TableName}}

{{range .Columns}}
// {{.ColumnName}} : {{.ColumnType}}
{{end}}
```

Use existing `.tmpl` files as reference for context field names and looping patterns.

## Maintaining templates from Velocity (`.vm`)

`internal/render/templates/vm/` holds legacy Velocity sources for diff/reference. They are **not** executed at runtime.

To bulk-convert `.vm` → `.tmpl`:

```bash
go run ./scripts/vm2tmpl/ \
  -src internal/render/templates/vm \
  -dst internal/render/templates/go
```

Hand-edit complex templates after conversion; then register paths and output names as above.

## Template categories

| Category | Effect |
|----------|--------|
| CRUD | Standard list + form page template |
| Tree | Tree-table page template |

Category is stored per table in SQLite and selects which Vue (or future UI) templates are included. Backend templates are shared; add category-specific templates in `baseTemplatesGo` if needed.

## Customizing without forking

For a private template set:

1. Fork or vendor this repo.
2. Replace files under `internal/render/templates/go/`.
3. Adjust `export.go` / `context.go` wiring.
4. Rebuild `mgl-gen`.

Future versions may support external template directories; today templates must be embedded at build time.
