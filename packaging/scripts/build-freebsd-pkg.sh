#!/usr/bin/env bash
set -euo pipefail
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

FREEBSD_MAJOR="${FREEBSD_MAJOR:-16}"
PKG_FORMAT="${PKG_FORMAT:-tzst}"
OUT_DIR="${OUT_DIR:-${REPO_ROOT}/dist/freebsd${FREEBSD_MAJOR}}"
ABI="${ABI:-FreeBSD:${FREEBSD_MAJOR}:${ARCH}}"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "${STAGE_DIR}"' EXIT

mkdir -p "${STAGE_DIR}/usr/local/bin" "${STAGE_DIR}/usr/local/share/doc/flow-tools" "${OUT_DIR}"

echo "Building flow-tools for FreeBSD ${FREEBSD_MAJOR} (${ARCH})..."
build_tools freebsd "${ARCH}" "${STAGE_DIR}/usr/local/bin"
[ -f "${REPO_ROOT}/README.md" ] && cp "${REPO_ROOT}/README.md" "${STAGE_DIR}/usr/local/share/doc/flow-tools/README.md"

sed \
  -e "s|__VERSION__|${VERSION}|g" \
  -e "s|__ARCH__|freebsd:${FREEBSD_MAJOR}:${ARCH}|g" \
  -e "s|__ABI__|${ABI}|g" \
  "${PKG_DIR}/freebsd/+MANIFEST.tmpl" > "${STAGE_DIR}/+MANIFEST"

if command -v pkg >/dev/null 2>&1; then
  pkg create -f "${PKG_FORMAT}" -m "${STAGE_DIR}" -r "${STAGE_DIR}" -o "${OUT_DIR}"
  echo "Created FreeBSD ${FREEBSD_MAJOR} .pkg (${PKG_FORMAT}) in ${OUT_DIR}"
else
  TARBALL="${OUT_DIR}/flow-tools-${VERSION}-freebsd${FREEBSD_MAJOR}-${ARCH}.tar.gz"
  tar -czf "${TARBALL}" -C "${STAGE_DIR}" usr +MANIFEST
  echo "pkg(8) not found; created staged tarball instead: ${TARBALL}"
fi