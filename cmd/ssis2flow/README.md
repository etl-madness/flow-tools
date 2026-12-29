# flow-tools

Companion CLI tools for [`etl-madness/flowcore`](https://github.com/etl-madness/flowcore).

## Tools

- **`ssis2flow`** — Convert Microsoft SSIS (`.dtsx`) packages into validated `flowcore` XML pipelines with migration reports.

## Quick Start

```bash
# Analyze an SSIS package without emitting XML
go run ./cmd/ssis2flow analyze path/to/package.dtsx

# Convert an SSIS package to flowcore XML + migration report (includes static connection strings by default)
go run ./cmd/ssis2flow convert path/to/package.dtsx --out ./output

# Omit static connection strings and emit empty variable placeholders instead
go run ./cmd/ssis2flow convert path/to/package.dtsx --out ./output --include-conn-strings=false

# Run unit tests with coverage
go test -v -cover ./...
```

## Layout

- `cmd/ssis2flow/` — CLI entrypoint (`analyze`, `convert`)
- `internal/ssis2flow/ssis/` — `.dtsx` XML structs and parser
- `internal/ssis2flow/mapper/` — Deterministic SSIS → `flowcore` XML mapper
- `pkg/flowxml/` — Shared `flowcore` XML model and serializer (matches `xsd/pipeline.xsd`)
- `pkg/report/` — Shared Markdown/JSON migration diagnostics report
