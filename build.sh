#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${OUT_DIR:-./bin}"
SCHEMA="${SCHEMA-dbo}"
PIPELINE_TABLE="${PIPELINE_TABLE:-flow_pipeline_content}"
OPTIONS_TABLE="${OPTIONS_TABLE:-flow_options_content}"
CONFIG_TABLE="${CONFIG_TABLE:-flow_config_content}"

mkdir -p "$OUT_DIR"

for tool in ssis2flow crypto_tool db_importer; do
  echo "Building $tool -> $OUT_DIR/$tool"
  if [ "$tool" = "db_importer" ]; then
    LDFLAGS="-X main.DefaultSchema=${SCHEMA} -X main.DefaultPipelineTable=${PIPELINE_TABLE} -X main.DefaultOptionsTable=${OPTIONS_TABLE} -X main.DefaultConfigTable=${CONFIG_TABLE}"
    echo "  db_importer overrides: schema='${SCHEMA}', pipeline='${PIPELINE_TABLE}', options='${OPTIONS_TABLE}', config='${CONFIG_TABLE}'"
    go build -ldflags "$LDFLAGS" -o "$OUT_DIR/$tool" "./cmd/$tool"
  else
    go build -o "$OUT_DIR/$tool" "./cmd/$tool"
  fi
done

echo "All flow-tools built successfully."