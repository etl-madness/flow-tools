#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=common.sh
. "${SCRIPT_DIR}/common.sh"

INSTALL_PREFIX="${INSTALL_PREFIX:-/opt/flow-tools}"
FREEBSD_MAJOR="${FREEBSD_MAJOR:-16}"
PKG_FORMAT="${PKG_FORMAT:-tzst}"
OUT_DIR="${OUT_DIR:-${REPO_ROOT}/dist/freebsd${FREEBSD_MAJOR}}"
ABI="${ABI:-FreeBSD:${FREEBSD_MAJOR}:${ARCH}}"
STAGE_DIR=$(mktemp -d)
trap 'rm -rf "${STAGE_DIR}"' EXIT

mkdir -p \
  "${STAGE_DIR}${INSTALL_PREFIX}/bin" \
  "${STAGE_DIR}${INSTALL_PREFIX}/share/doc/flow-tools" \
  "${STAGE_DIR}${INSTALL_PREFIX}/share/man/man1" \
  "${OUT_DIR}"

echo "Building flow-tools for FreeBSD ${FREEBSD_MAJOR} (${ARCH}) -> ${INSTALL_PREFIX}..."
build_tools freebsd "${ARCH}" "${STAGE_DIR}${INSTALL_PREFIX}/bin"
if [ -f "${REPO_ROOT}/README.md" ]; then
  cp "${REPO_ROOT}/README.md" "${STAGE_DIR}${INSTALL_PREFIX}/share/doc/flow-tools/README.md"
fi

for manpage in crypto_tool.1 db_importer.1 ssis2flow.1; do
  if [ -f "${PKG_DIR}/man/man1/${manpage}" ]; then
    cp "${PKG_DIR}/man/man1/${manpage}" "${STAGE_DIR}${INSTALL_PREFIX}/share/man/man1/${manpage}"
    chmod 0644 "${STAGE_DIR}${INSTALL_PREFIX}/share/man/man1/${manpage}"
  fi
done

sed \
  -e "s|__VERSION__|${VERSION}|g" \
  -e "s|__ARCH__|freebsd:${FREEBSD_MAJOR}:${ARCH}|g" \
  -e "s|__ABI__|${ABI}|g" \
  "${PKG_DIR}/freebsd/+MANIFEST.tmpl" > "${STAGE_DIR}/+MANIFEST"

if command -v pkg >/dev/null 2>&1; then
  (
    cd "${STAGE_DIR}${INSTALL_PREFIX}" &&
      find . -type f | sed 's|^\./||' | sort
  ) > "${STAGE_DIR}/plist"

  pkg create -f "${PKG_FORMAT}" \
    -m "${STAGE_DIR}" \
    -r "${STAGE_DIR}" \
    -p "${STAGE_DIR}/plist" \
    -o "${OUT_DIR}"

  PKG_FILE="${OUT_DIR}/flow-tools-${VERSION}.pkg"
  if [ ! -f "${PKG_FILE}" ]; then
    PKG_FILE=$(ls -t "${OUT_DIR}"/flow-tools-*.pkg 2>/dev/null | head -n 1 || true)
  fi
  echo "Created FreeBSD ${FREEBSD_MAJOR} package: ${PKG_FILE:-${OUT_DIR}}"
else
  TARBALL="${OUT_DIR}/flow-tools-${VERSION}-freebsd${FREEBSD_MAJOR}-${ARCH}.tar.gz"
  tar -czf "${TARBALL}" -C "${STAGE_DIR}" opt +MANIFEST
  echo "pkg(8) not found; created staged tarball instead: ${TARBALL}"
fi
