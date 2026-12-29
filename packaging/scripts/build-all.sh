#!/usr/bin/env bash
set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=== Building flow-tools packages for all supported OS targets ==="
"${SCRIPT_DIR}/build-freebsd-pkg.sh"
"${SCRIPT_DIR}/build-openbsd-pkg.sh"
"${SCRIPT_DIR}/build-deb.sh"
"${SCRIPT_DIR}/build-rpm.sh"
"${SCRIPT_DIR}/build-arch.sh"
"${SCRIPT_DIR}/build-macos-pkg.sh"
echo "=== Done. On Windows, run packaging/scripts/Build-Windows.ps1 ==="
