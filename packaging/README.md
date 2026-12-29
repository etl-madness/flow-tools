# flow-tools Packaging

Cross-platform packaging setup modeled after `flow-cli/packaging/`, covering **FreeBSD**, **Windows**, **Linux** (`.deb`, `.rpm`, Arch), **OpenBSD**, and **macOS**.

## Targets & Scripts

| OS / Format | Manifest / Template | Build Script |
| :--- | :--- | :--- |
| **FreeBSD** (`.pkg` / `.tar.gz`) | `freebsd/+MANIFEST.tmpl` | `scripts/build-freebsd-pkg.sh` |
| **Windows** (`.zip` / `.msi`) | `windows/flow-tools.wxs` | `scripts/Build-Windows.ps1` |
| **Debian/Ubuntu** (`.deb` / `.tar.gz`) | `nfpm.yaml` | `scripts/build-deb.sh` |
| **RHEL/Fedora** (`.rpm` / `.tar.gz`) | `nfpm.yaml`, `rpm/flow-tools.spec` | `scripts/build-rpm.sh` |
| **Arch Linux** (`.pkg.tar.zst` / `.tar.gz`) | `arch/PKGBUILD.tmpl` | `scripts/build-arch.sh` |
| **OpenBSD** (`.tgz` / `.tar.gz`) | `openbsd/DESCR`, `openbsd/PLIST.tmpl` | `scripts/build-openbsd-pkg.sh` |
| **macOS** (`.pkg` / `.tar.gz`) | `macos/Distribution.xml.tmpl` | `scripts/build-macos-pkg.sh` |

## Usage

### Default (dbo.flow_pipeline_content, etc.)

```sh
VERSION=1.0.0 ARCH=amd64 ./packaging/scripts/build-all.sh
```

### Custom schema and table names (FreeBSD 15)
```sh
# Custom schema and table names (FreeBSD 16)
FREEBSD_MAJOR=15 \
VERSION=1.0.0 \
SCHEMA=etl \
PIPELINE_TABLE=my_pipelines \
OPTIONS_TABLE=my_options \
CONFIG_TABLE=my_configs \
./packaging/scripts/build-freebsd-pkg.sh
```

# No schema prefix (common for SQLite / MySQL / Oracle)

```sh
FREEBSD_MAJOR=15 VERSION=1.0.0 SCHEMA="" ./packaging/scripts/build-freebsd-pkg.sh
```

### Custom schema and table names (FreeBSD 16)
```sh
# Custom schema and table names (FreeBSD 16)
FREEBSD_MAJOR=16 \
VERSION=1.0.0 \
SCHEMA=etl \
PIPELINE_TABLE=my_pipelines \
OPTIONS_TABLE=my_options \
CONFIG_TABLE=my_configs \
./packaging/scripts/build-freebsd-pkg.sh

# No schema prefix (common for SQLite / MySQL / Oracle)
FREEBSD_MAJOR=16 VERSION=1.0.0 SCHEMA="" ./packaging/scripts/build-freebsd-pkg.sh
```

### Custom schema and table names across all targets

```sh
VERSION=1.0.0 \
ARCH=amd64 \
SCHEMA=etl \
PIPELINE_TABLE=my_pipelines \
OPTIONS_TABLE=my_options \
CONFIG_TABLE=my_configs \
./packaging/scripts/build-all.sh
```

### No schema prefix (common for SQLite / MySQL / Oracle)

```bash
VERSION=1.0.0 ARCH=amd64 SCHEMA="" ./packaging/scripts/build-all.sh
```

### Build all Unix targets at once

```bash 
VERSION=1.0.0 ARCH=amd64 ./packaging/scripts/build-all.sh

### Build with custom db_importer schema/table overrides
VERSION=1.0.0 SCHEMA=etl PIPELINE_TABLE=my_pipelines ./packaging/scripts/build-all.sh
```

### Build all Windows targets at once

On Windows:
```powershell
.\packaging\scripts\Build-Windows.ps1 -Version 1.0.0 -Schema dbo
```
