#!/usr/bin/env bash
set -euo pipefail
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

OUT_DIR="${OUT_DIR:-${REPO_ROOT}/dist/linux}"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "${STAGE_DIR}"' EXIT
mkdir -p "${OUT_DIR}"

echo "Building flow-tools .rpm (${ARCH})..."
build_tools linux "${ARCH}" "${STAGE_DIR}/usr/local/bin"

if command -v nfpm >/dev/null 2>&1; then
  export NFPM_ARCH="${ARCH}" VERSION STAGE_DIR REPO_ROOT
  nfpm package -f "${PKG_DIR}/nfpm.yaml" -p rpm -t "${OUT_DIR}/flow-tools-${VERSION}-1.${ARCH}.rpm"
else
  TARBALL="${OUT_DIR}/flow-tools-${VERSION}-linux-${ARCH}-rpm.tar.gz"
  tar -czf "${TARBALL}" -C "${STAGE_DIR}" usr
  echo "nfpm not found; created tarball instead: ${TARBALL}"
fi
