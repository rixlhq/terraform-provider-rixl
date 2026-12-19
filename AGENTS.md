# Agent notes for terraform-provider-rixl

## Build / test / lint / docs

```bash
mise run fmt
mise run build
mise run test
mise run lint
mise run docs
mise run docs-check
```

Or run all local verification tasks at once:

```bash
mise run
```

## Documentation & Examples Checklist

Repo checks are written in Go (tests under `internal/provider/`), not Python or shell scripts. `internal/provider/docs_consistency_test.go` and `internal/provider/all_schemas_test.go` enforce this checklist automatically in `go test` / CI / `lefthook`.

When adding or changing a **resource**:
- Add `Description` and `MarkdownDescription` on the resource schema and every top-level (and nested) attribute.
- Add `templates/resources/<short_name>.md.tmpl` with a valid `subcategory` (see `mise.toml` `docs-check`) and dynamic `{{ .Description }}` expressions (do not hardcode descriptions).
- Add `examples/resources/rixl_<short_name>/resource.tf`.
- If the resource implements `ImportState`, add `examples/resources/rixl_<short_name>/import.sh` with the exact verified import ID format (and keep `{{ if .HasImport }}` in the template). Otherwise, add an explicit `## Import` section stating that it does not currently support `terraform import` and linking any read-only data source alternative.
- Link it in `templates/index.md.tmpl`, `README.md`, `templates/guides/api-coverage.md`, and `templates/guides/importing-and-state-management.md` under its matching subcategory.

When adding or changing a **data source**:
- Add `examples/data-sources/rixl_<short_name>/data-source.tf` using only real schema attributes.
- Ensure `templates/data-sources/<short_name>.md.tmpl` has a valid `subcategory` and dynamic `{{ .Description }}` expressions.
- Link it in `templates/index.md.tmpl`, `README.md`, and `templates/guides/api-coverage.md` under its matching subcategory.
- Note: `internal/provider/*_data_source_gen.go` files are generated — do not hand-edit them.

When adding or changing a **guide**:
- Put the source under `templates/guides/<slug>.md` with `subcategory: "Guides"`, `page_title`, and `description`.
- Link it from `templates/index.md.tmpl` and `README.md`.

General rules:
- Use extensionless relative links inside `templates/` (e.g. `../data-sources/video`, `guides/getting-started`) so links resolve on the Terraform/OpenTofu Registry.
- Keep `examples/**/*.tf` formatted with `terraform fmt`.
- Always run `mise run docs` and `mise run docs-check` after changing schemas, templates, or examples, and commit regenerated `docs/` files.
- Use Conventional Commits (`feat(...)`, `fix(...)`, `chore(...)`, etc.) so `release-please` versions releases accurately.
