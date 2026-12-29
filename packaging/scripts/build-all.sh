#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

echo "=== Building flow-tools packages for all supported OS targets ==="
FREEBSD_MAJOR=14 sh "${SCRIPT_DIR}/build-freebsd-pkg.sh"
FREEBSD_MAJOR=16 sh "${SCRIPT_DIR}/build-freebsd-pkg.sh"
sh "${SCRIPT_DIR}/build-openbsd-pkg.sh"
sh "${SCRIPT_DIR}/build-deb.sh"
sh "${SCRIPT_DIR}/build-rpm.sh"
sh "${SCRIPT_DIR}/build-arch.sh"
sh "${SCRIPT_DIR}/build-macos-pkg.sh"
echo "=== Done. On Windows, run packaging/scripts/Build-Windows.ps1 ==="
