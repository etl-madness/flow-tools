#!/bin/sh
set -eu

# Resolve script directory without BASH_SOURCE
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "${SCRIPT_DIR}/../.." && pwd)
PKG_DIR="${REPO_ROOT}/packaging"
VERSION="${VERSION:-1.0.0}"
ARCH="${ARCH:-amd64}"

SCHEMA="${SCHEMA-dbo}"
PIPELINE_TABLE="${PIPELINE_TABLE:-flow_pipeline_content}"
OPTIONS_TABLE="${OPTIONS_TABLE:-flow_options_content}"
CONFIG_TABLE="${CONFIG_TABLE:-flow_config_content}"

build_tools() {
  goos="$1"
  goarch="$2"
  out_dir="$3"
  ext="${4:-}"

  mkdir -p "${out_dir}"
  for tool in ssis2flow crypto_tool db_importer; do
    out_bin="${out_dir}/${tool}${ext}"
    echo "  -> ${tool}${ext} (${goos}/${goarch})"
    if [ "${tool}" = "db_importer" ]; then
      ldflags="-s -w -X main.DefaultSchema=${SCHEMA} -X main.DefaultPipelineTable=${PIPELINE_TABLE} -X main.DefaultOptionsTable=${OPTIONS_TABLE} -X main.DefaultConfigTable=${CONFIG_TABLE}"
      GOOS="${goos}" GOARCH="${goarch}" CGO_ENABLED=0 go build -ldflags "${ldflags}" -o "${out_bin}" "${REPO_ROOT}/cmd/${tool}"
    else
      GOOS="${goos}" GOARCH="${goarch}" CGO_ENABLED=0 go build -ldflags "-s -w" -o "${out_bin}" "${REPO_ROOT}/cmd/${tool}"
    fi
    chmod 0755 "${out_bin}"
  done
}
