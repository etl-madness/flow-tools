#!/usr/bin/env bash
set -euo pipefail
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

OUT_DIR="${OUT_DIR:-${REPO_ROOT}/dist/macos}"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "${STAGE_DIR}"' EXIT
mkdir -p "${STAGE_DIR}/usr/local/bin" "${OUT_DIR}"

echo "Building flow-tools for macOS (${ARCH})..."
build_tools darwin "${ARCH}" "${STAGE_DIR}/usr/local/bin"

if command -v pkgbuild >/dev/null 2>&1 && command -v productbuild >/dev/null 2>&1; then
  COMP_PKG="${STAGE_DIR}/flow-tools-component.pkg"
  pkgbuild --root "${STAGE_DIR}/usr" --install-location /usr \
    --identifier "com.etl-madness.flow-tools" --version "${VERSION}" "${COMP_PKG}"
  sed -e "s|__VERSION__|${VERSION}|g" "${PKG_DIR}/macos/Distribution.xml.tmpl" > "${STAGE_DIR}/Distribution.xml"
  productbuild --distribution "${STAGE_DIR}/Distribution.xml" --package-path "${STAGE_DIR}" \
    "${OUT_DIR}/flow-tools-${VERSION}-darwin-${ARCH}.pkg"
else
  TARBALL="${OUT_DIR}/flow-tools-${VERSION}-darwin-${ARCH}.tar.gz"
  tar -czf "${TARBALL}" -C "${STAGE_DIR}" usr
  echo "pkgbuild/productbuild not found; created staged tarball instead: ${TARBALL}"
fi
