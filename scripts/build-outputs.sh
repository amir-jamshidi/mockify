#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUTPUT_DIR="${ROOT_DIR}/outputs"

TARGETS=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
  "windows/arm64"
)

mkdir -p "${OUTPUT_DIR}"

echo "Building Mockify outputs into ${OUTPUT_DIR}"

for target in "${TARGETS[@]}"; do
  goos="${target%%/*}"
  goarch="${target##*/}"
  target_dir="${OUTPUT_DIR}/${goos}-${goarch}"
  binary_name="mockify"

  if [[ "${goos}" == "windows" ]]; then
    binary_name="mockify.exe"
  fi

  mkdir -p "${target_dir}"

  echo "  -> ${goos}/${goarch}"
  CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" \
    go build -trimpath -ldflags="-s -w" -o "${target_dir}/${binary_name}" "${ROOT_DIR}"
done

echo "Done."
