#!/usr/bin/env bash
set -euo pipefail
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

OUT_DIR="${OUT_DIR:-${REPO_ROOT}/dist/openbsd}"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "${STAGE_DIR}"' EXIT
mkdir -p "${STAGE_DIR}/bin" "${STAGE_DIR}/share/doc/flow-tools" "${OUT_DIR}"

echo "Building flow-tools for OpenBSD (${ARCH})..."
build_tools openbsd "${ARCH}" "${STAGE_DIR}/bin"
[ -f "${REPO_ROOT}/README.md" ] && cp "${REPO_ROOT}/README.md" "${STAGE_DIR}/share/doc/flow-tools/README.md"

if command -v pkg_create >/dev/null 2>&1; then
  pkg_create -A "${ARCH}" -d "${PKG_DIR}/openbsd/DESCR" -D COMMENT="Flow ETL Platform CLI tools" \
    -D FULLPKGPATH="sysutils/flow-tools" -D MAINTAINER="etl-madness" \
    -f "${PKG_DIR}/openbsd/PLIST.tmpl" -p /usr/local -B "${STAGE_DIR}" \
    "${OUT_DIR}/flow-tools-${VERSION}.tgz"
else
  TARBALL="${OUT_DIR}/flow-tools-${VERSION}-openbsd-${ARCH}.tar.gz"
  tar -czf "${TARBALL}" -C "${STAGE_DIR}" bin share
  echo "pkg_create not found; created staged tarball instead: ${TARBALL}"
fi
