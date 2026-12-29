# flow-tools

Companion command-line tools for the [**Flow ETL Platform**](https://github.com/etl-madness/flowcore) — supporting SSIS migration, cryptographic packaging, and metadata database management across **FlowCore**, **Flow**, **Flow-CLI**, **Flow-API**, **Flow-Insights**, and **Flow-UI**.

All tools live under `cmd/` in this monorepo and compile as standalone cross-platform Go binaries.

## Flow ETL Platform Ecosystem

`flow-tools` is the companion CLI tooling tier for the **Flow ETL Platform**:

| Component | Role | Repository |
| :--- | :--- | :--- |
| **FlowCore** | Foundational Go library (shared infrastructure, AST, XSD/semantic validator, isolated registry, stream ETL) | [etl-madness/flowcore](https://github.com/etl-madness/flowcore) |
| **Flow** | Embeddable Go ETL & workflow engine (+ optional local HTMX visual builder) | [etl-madness/flow](https://github.com/etl-madness/flow) |
| **Flow-CLI** | Standalone cross-platform CLI pipeline runner | [etl-madness/flow-cli](https://github.com/etl-madness/flow-cli) |
| **Flow-API** | Centralized REST/SSE execution, auth/RBAC, granular ACLs, crypto & audit service | [etl-madness/flow-api](https://github.com/etl-madness/flow-api) |
| **Flow-Insights** | Reporting & analytics REST API for pipeline performance and operational metrics | [etl-madness/flow-insights-api](https://github.com/etl-madness/flow-insights-api) |
| **Flow-UI** | .NET 10 / Blazor Server management console (strictly API-driven via `Flow-API`) | [etl-madness/flow-ui](https://github.com/etl-madness/flow-ui) |
| **Flow-Tools** *(this repo)* | Companion CLIs for SSIS conversion, cryptography & DB artifact import/export | [etl-madness/flow-tools](https://github.com/etl-madness/flow-tools) |

### Ecosystem References & Parity

* **Pipeline Schema (`ssis2flow`):** Generated XML targets [`xsd/pipeline.xsd`](https://github.com/etl-madness/flowcore/blob/main/xsd/pipeline.xsd) in `flowcore` and executes directly in `Flow`, `Flow-CLI`, `Flow-API`, and `Flow-UI`.
* **Security & Envelope Formats (`crypto_tool`):** Matches the `Verify -> Decrypt -> Parse -> Execute` lifecycle in [`pkg/flowcrypto/`](https://github.com/etl-madness/flow/blob/main/pkg/flowcrypto) (`FLOWENC:v1:` AES-256-GCM encryption and `FLOWSIGNED:v1:` / OpenSSL / PKCS#7 / OpenPGP signatures), which is also exposed over REST by `Flow-API` (`/api/v1/crypto/*`) and interactively in `Flow-UI`.
* **Shared Metadata Tables (`db_importer`):** Reads/writes the same `flow_pipeline_content`, `flow_options_content`, and `flow_config_content` tables used by `Flow`, `Flow-CLI`, `Flow-API`, and `Flow-UI` (with `dbo.` schema prefix by default on SQL Server and PostgreSQL).
* **Database URI Execution:** Artifacts imported by `db_importer` can be executed directly with `Flow-CLI` using `sql://` URIs, or managed and triggered via `Flow-API` and `Flow-UI`.
* **Configuration & Options Override Order:** `Base Pipeline XML -> -options XML -> -config XML -> CLI -vars` (validated against [`xsd/options.xsd`](https://github.com/etl-madness/flow-cli/blob/main/xsd/options.xsd)).

## Tools Overview

| Tool | Path | Summary |
| :--- | :--- | :--- |
| **`ssis2flow`** | `cmd/ssis2flow` | Converts Microsoft SSIS (`.dtsx`) packages into XSD-valid `flowcore` XML pipelines with migration reports. |
| **`crypto_tool`** | `cmd/crypto_tool` | Encrypts/decrypts files, generates symmetric keys and asymmetric keypairs, and signs/verifies digital signatures. |
| **`db_importer`** | `cmd/db_importer` | Imports and exports `flowcore` pipeline, options, and config XML into/from SQL Server (with optional AES-256-GCM encryption). |

## Typical End-to-End Workflow

1. **Convert** a legacy SSIS package: `ssis2flow convert package.dtsx --out ./output`
2. **Encrypt / Sign** (optional): `crypto_tool -action encrypt -in ./output/package.xml -out ./output/package.xml.enc -key-file secret.key`
3. **Import** into the shared metadata DB: `db_importer -dsn "<DSN>" -table pipeline -name "package" -file ./output/package.xml.enc -encrypted -key-file secret.key`
4. **Execute & Monitor** via `Flow-CLI`, `Flow-API`, or `Flow-UI`.

## Repository Layout

```text
flow-tools/
├── cmd/
│   ├── ssis2flow/          # SSIS (.dtsx) -> flowcore XML converter CLI
│   ├── crypto_tool/        # Encryption, signing & keygen CLI
│   └── db_importer/        # SQL Server XML importer/exporter CLI
├── internal/
│   └── ssis2flow/          # SSIS parser & deterministic XML mapper
├── pkg/
│   ├── flowxml/            # Shared flowcore XML model & serializer (xsd/pipeline.xsd)
│   └── report/             # Shared Markdown/JSON migration diagnostics report
├── packaging/              # Cross-platform OS packaging (FreeBSD, Windows, Linux, OpenBSD, macOS)
│   ├── arch/               # Arch Linux PKGBUILD template
│   ├── freebsd/            # FreeBSD pkg(8) +MANIFEST template
│   ├── macos/              # macOS Distribution.xml template
│   ├── openbsd/            # OpenBSD DESCR & PLIST templates
│   ├── rpm/                # RPM spec file
│   ├── windows/            # WiX Toolset v4 MSI definition (flow-tools.wxs)
│   ├── nfpm.yaml           # Debian/Ubuntu (.deb) & RHEL/Fedora (.rpm) config
│   └── scripts/            # Per-OS build scripts, common.sh, and build-all.sh
├── build.ps1               # Windows build script (supports db_importer overrides)
├── build.sh                # Linux/macOS/FreeBSD build script (supports db_importer overrides)
└── .github/workflows/ci.yml
```

## Building & Testing

### Using the Build Scripts (Recommended)

Both `build.ps1` (Windows) and `build.sh` (Linux/macOS/FreeBSD) compile all three tools into `./bin/` and support build-time `-ldflags` overrides for `db_importer`'s default schema and table names.

#### PowerShell (`build.ps1`)

```powershell
# Default build (dbo.flow_pipeline_content, dbo.flow_options_content, dbo.flow_config_content)
.\build.ps1

# Custom schema and table names for db_importer
.\build.ps1 -Schema 'etl' -PipelineTable 'my_pipelines' -OptionsTable 'my_options' -ConfigTable 'my_configs'

# Omit schema prefix (e.g., SQLite / MySQL / Oracle)
.\build.ps1 -Schema ''
```

#### Bash (`build.sh`)

```bash
# Default build
./build.sh

# Custom schema and table names for db_importer
SCHEMA=etl PIPELINE_TABLE=my_pipelines OPTIONS_TABLE=my_options CONFIG_TABLE=my_configs ./build.sh

# Omit schema prefix (empty SCHEMA is preserved)
SCHEMA="" ./build.sh

# Custom output directory
OUT_DIR=./dist ./build.sh
```

### Direct `go build`

Build all tools at once:

```bash
go build ./...
```

Or build an individual binary:

```bash
# Linux / macOS / FreeBSD
go build -o ssis2flow   ./cmd/ssis2flow
go build -o crypto_tool ./cmd/crypto_tool
go build -o db_importer ./cmd/db_importer

# Windows
go build -o ssis2flow.exe   ./cmd/ssis2flow
go build -o crypto_tool.exe ./cmd/crypto_tool
go build -o db_importer.exe ./cmd/db_importer
```

Run the test suite with coverage:

```bash
go test -v -cover ./...
```

## Packaging

Cross-platform packaging is modeled after `flow-cli/packaging/` and lives under `packaging/`. All scripts cross-compile `ssis2flow`, `crypto_tool`, and `db_importer` with `CGO_ENABLED=0` and `-ldflags "-s -w"`, and support the same `db_importer` schema/table build-time overrides.

### Supported Targets

| OS / Format | Manifest / Template | Build Script | Fallback (if packager missing) |
| :--- | :--- | :--- | :--- |
| **FreeBSD** (`.pkg`) | `packaging/freebsd/+MANIFEST.tmpl` | `packaging/scripts/build-freebsd-pkg.sh` | `.tar.gz` (if `pkg` missing) |
| **Windows** (`.zip` / `.msi`) | `packaging/windows/flow-tools.wxs` | `packaging/scripts/Build-Windows.ps1` | `.zip` only (if `wix` missing) |
| **Debian / Ubuntu** (`.deb`) | `packaging/nfpm.yaml` | `packaging/scripts/build-deb.sh` | `.tar.gz` (if `nfpm` missing) |
| **RHEL / Fedora** (`.rpm`) | `packaging/nfpm.yaml`, `packaging/rpm/flow-tools.spec` | `packaging/scripts/build-rpm.sh` | `.tar.gz` (if `nfpm` missing) |
| **Arch Linux** (`.pkg.tar.zst`) | `packaging/arch/PKGBUILD.tmpl` | `packaging/scripts/build-arch.sh` | `.tar.gz` (if `makepkg` missing) |
| **OpenBSD** (`.tgz`) | `packaging/openbsd/DESCR`, `packaging/openbsd/PLIST.tmpl` | `packaging/scripts/build-openbsd-pkg.sh` | `.tar.gz` (if `pkg_create` missing) |
| **macOS** (`.pkg`) | `packaging/macos/Distribution.xml.tmpl` | `packaging/scripts/build-macos-pkg.sh` | `.tar.gz` (if `pkgbuild`/`productbuild` missing) |

### Building All Unix Packages

```bash
# Default (version 1.0.0, amd64, dbo.* tables)
./packaging/scripts/build-all.sh

# Custom version, arch, and db_importer overrides
VERSION=1.0.0 ARCH=amd64 SCHEMA=etl PIPELINE_TABLE=my_pipelines ./packaging/scripts/build-all.sh
```

### Building an Individual Target

```bash
# FreeBSD
VERSION=1.0.0 ARCH=amd64 ABI=FreeBSD:14:amd64 ./packaging/scripts/build-freebsd-pkg.sh

# OpenBSD
VERSION=1.0.0 ARCH=amd64 ./packaging/scripts/build-openbsd-pkg.sh

# Debian / Ubuntu (.deb) & RHEL / Fedora (.rpm)
VERSION=1.0.0 ARCH=amd64 ./packaging/scripts/build-deb.sh
VERSION=1.0.0 ARCH=amd64 ./packaging/scripts/build-rpm.sh

# Arch Linux
VERSION=1.0.0 ARCH=amd64 ./packaging/scripts/build-arch.sh

# macOS
VERSION=1.0.0 ARCH=arm64 ./packaging/scripts/build-macos-pkg.sh
```

### Building Windows Packages (`.zip` & `.msi`)

```powershell
# Default (amd64, dbo.* tables)
.\packaging\scripts\Build-Windows.ps1

# Custom version, arch, and db_importer overrides
.\packaging\scripts\Build-Windows.ps1 -Version 1.0.0 -Arch amd64 -Schema etl -PipelineTable my_pipelines
```

Outputs are written to `dist/<os>/` (e.g., `dist/freebsd/`, `dist/windows/`, `dist/linux/`).

## 1. `ssis2flow` — SSIS to Flowcore Converter

Parses SSIS `.dtsx` packages and emits `flowcore` XML conforming to `xsd/pipeline.xsd`, plus `.report.md` and `.report.json` migration diagnostics.

### Quick Start

```bash
# Display embedded build version info
ssis2flow -version

# Analyze an SSIS package without emitting XML
go run ./cmd/ssis2flow analyze path/to/package.dtsx

# Convert an SSIS package (includes static connection strings by default)
go run ./cmd/ssis2flow convert path/to/package.dtsx --out ./output

# Omit static connection strings and emit empty variable placeholders instead
go run ./cmd/ssis2flow convert path/to/package.dtsx --out ./output --include-conn-strings=false
```

### What It Handles

* **Connection Managers:** Resolves both `DTSID` GUIDs and `refId` paths to defined `<database>` names, and translates dynamic `PropertyExpression` variables (`@[User::Var]` → `{{User_Var}}`).
* **Control Flow Ordering:** Topologically sorts executables using `PrecedenceConstraints`.
* **Execute SQL Tasks & Sequence Containers:** Maps to `<sql>` and `<group>` nodes.
* **Data Flow Tasks:** Converts simple `OLEDBSource` → `OLEDBDestination` copies directly to `<sql_bulk>`; stubs complex Data Flows, Script Tasks, and unknown tasks as failing `<script>` placeholders flagged for manual review.

## 2. `crypto_tool` — Encryption, Signing & Key Management

A zero-dependency cross-platform utility for symmetric encryption/decryption, digital signature signing/verification, and keypair generation for Flow pipelines, options, configs, and generic files.

### Common Commands

```bash
# Generate a 256-bit symmetric key
crypto_tool -gen-key -out flow_key.txt

# Encrypt / decrypt a file (prefer -key-file or FLOW_SECURE_KEY in production)
crypto_tool -action encrypt -in scripts.xml -out scripts.xml.enc -key-file flow_key.txt
crypto_tool -action decrypt -in scripts.xml.enc -out scripts.xml -key-file flow_key.txt

# Generate keypairs (rsa, ecdsa, ed25519, or pgp)
crypto_tool -action gen-keypair -keypair-type rsa -bits 2048 \
  -out-priv priv.pem -out-pub pub.pem -out-cert cert.pem -cn "Flow Code Signer"

# Sign a file (openssl, pkcs7, or pgp; add -wrap for a self-contained envelope)
crypto_tool -action sign -in scripts.xml -out scripts.xml.sig -private-key priv.pem -sig-type openssl

# Verify a signature
crypto_tool -action verify -in scripts.xml -signature scripts.xml.sig -public-key pub.pem
```

### Key Resolution Precedence

1. `-key-file <path>` *(Recommended — avoids exposing secrets in process listings)*
2. `-secure-key` / `-key` CLI flag *(emits a warning to `stderr`)*
3. `FLOW_SECURE_KEY` environment variable
4. `SECURE_KEY` environment variable

## 3. `db_importer` — SQL Server Pipeline Importer/Exporter

Imports and exports `flowcore` XML (`pipeline`, `options`, and `config`) into/from SQL Server, with optional AES-256-GCM encryption (PBKDF2 key derivation). Exported decrypted files are automatically restricted to `0600` permissions.

> **Note:** Currently tested with SQL Server. Default schema and table names can be overridden at build time via `build.ps1` / `build.sh`.

### Database Table-Name Parity (`db_importer` ↔ Flow ETL Platform)

`db_importer` writes directly to the shared metadata tables consumed by `Flow`, `Flow-CLI`, `Flow-API`, and `Flow-UI`:

| `-table` Flag | Target Table | XML Column | Notes |
| :--- | :--- | :--- | :--- |
| `pipeline` | `dbo.flow_pipeline_content` | `PipelineXML` | Stores `<pipeline>` XML (plaintext, `FLOWENC:v1:`, or `FLOWSIGNED:v1:`). |
| `options` | `dbo.flow_options_content` | `OptionsXML` | Stores reusable `<cli_options>` execution profiles. |
| `config` | `dbo.flow_config_content` | `ConfigXML` | Stores environment-specific `<Configuration>` override profiles. |

> **Note:** On **SQL Server** and **PostgreSQL**, tables use the `dbo.` schema prefix by default. On **SQLite**, **MySQL/MariaDB**, and **Oracle**, the `dbo.` prefix is stripped automatically by `Flow-API`.

### Required Tables

```sql
CREATE TABLE dbo.flow_pipeline_content (
    [Id] BIGINT IDENTITY PRIMARY KEY,
    [Name] VARCHAR(120),
    [Tag] VARCHAR(4000),
    [Description] VARCHAR(256),
    [CreatedOnUTC] DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    [Enabled] BIT DEFAULT 1,
    [PipelineXML] NVARCHAR(MAX) NOT NULL
);

CREATE TABLE dbo.flow_options_content (
    [Id] BIGINT IDENTITY PRIMARY KEY,
    [Name] VARCHAR(120),
    [Tag] VARCHAR(4000),
    [Description] VARCHAR(256),
    [CreatedOnUTC] DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    [Enabled] BIT DEFAULT 1,
    [OptionsXML] NVARCHAR(MAX) NOT NULL
);

CREATE TABLE dbo.flow_config_content (
    [Id] BIGINT IDENTITY PRIMARY KEY,
    [Name] VARCHAR(120),
    [Tag] VARCHAR(4000),
    [Description] VARCHAR(256),
    [CreatedOnUTC] DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    [Enabled] BIT DEFAULT 1,
    [ConfigXML] NVARCHAR(MAX) NOT NULL
);
```

### Common Commands

```bash
# Import pipeline XML
go run ./cmd/db_importer -dsn "sqlserver://sa:Password123!@localhost:1433?database=master&trustServerCertificate=true" \
  -table pipeline -name "github_ai_credit_usage" -file "github_ai_credit_usage.xml" -desc "Pipeline description"

# Import with encryption (key read from file)
go run ./cmd/db_importer -dsn "sqlserver://sa:Password123!@localhost:1433?database=master&trustServerCertificate=true" \
  -table pipeline -name "github_ai_credit_usage" -file "github_ai_credit_usage.xml" -encrypted -key-file "/path/to/secret.key"

# Export and decrypt (written with 0600 permissions)
go run ./cmd/db_importer -action export -dsn "sqlserver://sa:Password123!@localhost:1433?database=master&trustServerCertificate=true" \
  -table pipeline -name "github_ai_credit_usage" -file "decrypted.xml" -encrypted -key-file "/path/to/secret.key"
```

### Key Resolution Precedence

1. `-secure-key` CLI flag *(emits process-exposure warning)*
2. `-key-file <path>` *(recommended)*
3. `FLOW_SECURE_KEY` environment variable
4. `SECURE_KEY` environment variable