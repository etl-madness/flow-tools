#!/usr/bin/env bash
set -euo pipefail
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

OUT_DIR="${OUT_DIR:-${REPO_ROOT}/dist/arch}"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "${STAGE_DIR}"' EXIT
mkdir -p "${OUT_DIR}"

echo "Building flow-tools for Arch Linux (${ARCH})..."
build_tools linux "${ARCH}" "${STAGE_DIR}"

sed -e "s|__VERSION__|${VERSION}|g" "${PKG_DIR}/arch/PKGBUILD.tmpl" > "${STAGE_DIR}/PKGBUILD"

if command -v makepkg >/dev/null 2>&1; then
  (cd "${STAGE_DIR}" && makepkg -f --nodeps && mv ./*.pkg.tar.* "${OUT_DIR}/")
else
  TARBALL="${OUT_DIR}/flow-tools-${VERSION}-arch-${ARCH}.tar.gz"
  tar -czf "${TARBALL}" -C "${STAGE_DIR}" ssis2flow crypto_tool db_importer PKGBUILD
  echo "makepkg not found; created staged tarball instead: ${TARBALL}"
fi
